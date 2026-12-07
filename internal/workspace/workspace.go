// Package workspace is the filesystem side of the explorer: one chosen root,
// relative slash paths, no symlink following, no overwrite, no hard delete.
// It knows nothing about SQLite, events or the UI; package main audits every mutation.
package workspace

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	TrashName = ".lykos-papierkorb"
	MaxBytes  = int64(2 << 20)
	listLimit = 5000
	pathLimit = 1024
)

// Error carries a German message that is safe to show to the user.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

func fail(message string) error { return &Error{message} }

// Entry is one visible directory item.
type Entry struct {
	Name     string    `json:"name"`
	Path     string    `json:"path"`
	Dir      bool      `json:"dir"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"-"`
}

// Text is a decoded UTF-8 file: LF-only text plus what is needed to write it back.
type Text struct {
	Text string
	Hash string
	Size int64
	EOL  string
}

// Target is a resolved path inside the root.
type Target struct {
	Full     string
	Relative string
	Parts    []string
}

// IsRoot reports whether the target is the workspace root itself.
func (t Target) IsRoot() bool { return len(t.Parts) == 0 }

// Name is the last path element.
func (t Target) Name() string { return t.Parts[len(t.Parts)-1] }

// Within reports whether candidate equals base or lies below it.
func Within(base, candidate string) bool {
	relative, err := filepath.Rel(base, candidate)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}

// linked reports a symlink or Windows junction.
func linked(info os.FileInfo) bool {
	return info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0
}

// noLinkedAncestors refuses a path whose existing components include a link.
func noLinkedAncestors(path string) error {
	for current := filepath.Clean(path); ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if linked(info) {
			return errors.New("link in path")
		}
		if filepath.Dir(current) == current {
			return nil
		}
	}
}

// CanonicalRoot validates a user-chosen folder and keeps it apart from private app data.
func CanonicalRoot(candidate, privateDir string) (string, error) {
	candidate = strings.TrimSpace(candidate)
	if candidate == "" || !filepath.IsAbs(candidate) {
		return "", fail("Arbeitsordner muss ein absoluter Pfad sein.")
	}
	candidate = filepath.Clean(candidate)
	if err := noLinkedAncestors(candidate); err != nil {
		return "", fail("Arbeitsordner fehlt oder enthält eine Verknüpfung.")
	}
	info, err := os.Stat(candidate)
	if err != nil || !info.IsDir() {
		return "", fail("Arbeitsordner ist kein Ordner.")
	}
	private, err := filepath.Abs(privateDir)
	if err != nil {
		return "", err
	}
	if Within(candidate, private) || Within(private, candidate) {
		return "", fail("Arbeitsordner darf die privaten App-Daten weder enthalten noch darin liegen.")
	}
	return candidate, nil
}

// splitRelative turns user input into validated path elements.
func splitRelative(relative string) ([]string, error) {
	relative = strings.Trim(strings.ReplaceAll(strings.TrimSpace(relative), "\\", "/"), "/")
	if len(relative) > pathLimit {
		return nil, fail("Pfad ist zu lang.")
	}
	if relative == "" {
		return nil, nil
	}
	parts := strings.Split(relative, "/")
	for _, part := range parts {
		if !validName(part) {
			return nil, fail("Ungültiger Dateiname oder Pfad: " + relative)
		}
	}
	return parts, nil
}

// validName refuses traversal, Windows-reserved characters, streams and trailing dots/spaces.
func validName(part string) bool {
	return part != "" && part != "." && part != ".." &&
		!strings.ContainsAny(part, ":*?\"<>|") &&
		!strings.ContainsFunc(part, unicode.IsControl) &&
		strings.TrimRight(part, " .") == part
}

// Resolve maps a relative path into root without following links.
func Resolve(root, relative string) (Target, error) {
	parts, err := splitRelative(relative)
	if err != nil {
		return Target{}, err
	}
	full := filepath.Join(append([]string{root}, parts...)...)
	if !Within(root, full) {
		return Target{}, fail("Pfad liegt außerhalb des Arbeitsordners.")
	}
	current := root
	for _, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil {
			return Target{}, err
		}
		if linked(info) {
			return Target{}, fail("Verknüpfungen (Symlink/Junction) werden nicht verfolgt.")
		}
	}
	return Target{Full: full, Relative: strings.Join(parts, "/"), Parts: parts}, nil
}

// Hidden names are never listed.
func Hidden(name string) bool { return name == ".git" || name == TrashName }

// Protected targets are never changed through the explorer.
func Protected(t Target) bool {
	for _, part := range t.Parts {
		if strings.EqualFold(part, ".git") || strings.EqualFold(part, TrashName) {
			return true
		}
	}
	return false
}

// Mutable reports whether a target may be created, changed, moved or trashed.
func Mutable(t Target) bool { return !t.IsRoot() && !Protected(t) }

// List returns visible entries, folders first, case-insensitive by name.
func List(t Target) ([]Entry, error) {
	items, err := os.ReadDir(t.Full)
	if err != nil {
		return nil, fail("Ordner nicht lesbar: " + t.Relative)
	}
	entries := make([]Entry, 0, len(items))
	for _, item := range items {
		if len(entries) >= listLimit {
			break
		}
		if entry, ok := toEntry(t, item); ok {
			entries = append(entries, entry)
		}
	}
	sortEntries(entries)
	return entries, nil
}

func toEntry(parent Target, item os.DirEntry) (Entry, bool) {
	if Hidden(item.Name()) {
		return Entry{}, false
	}
	info, err := item.Info()
	if err != nil || linked(info) {
		return Entry{}, false
	}
	path := item.Name()
	if parent.Relative != "" {
		path = parent.Relative + "/" + item.Name()
	}
	entry := Entry{Name: item.Name(), Path: path, Dir: item.IsDir(), Modified: info.ModTime()}
	if !entry.Dir {
		entry.Size = info.Size()
	}
	return entry, true
}

func sortEntries(entries []Entry) {
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Dir != entries[j].Dir {
			return entries[i].Dir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
}

// HashBytes is the hex SHA-256 of raw file bytes.
func HashBytes(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// ReadText loads a bounded UTF-8 text file.
func ReadText(t Target) (Text, error) {
	info, err := os.Lstat(t.Full)
	if err != nil || !info.Mode().IsRegular() {
		return Text{}, fail("Datei nicht gefunden: " + t.Relative)
	}
	if info.Size() > MaxBytes {
		return Text{}, fail("Datei ist größer als 2 MiB und wird nicht im Editor geöffnet.")
	}
	raw, err := os.ReadFile(t.Full)
	if err != nil {
		return Text{}, fail("Datei nicht lesbar: " + t.Relative)
	}
	return DecodeText(raw)
}

// DecodeText refuses binary data and normalizes CRLF to LF, remembering the style.
func DecodeText(raw []byte) (Text, error) {
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return Text{}, fail("Binärdatei oder kein UTF-8: wird nicht im Editor geöffnet.")
	}
	text, eol := string(raw), "lf"
	if strings.Contains(text, "\r\n") {
		text, eol = strings.ReplaceAll(text, "\r\n", "\n"), "crlf"
	}
	return Text{Text: text, Hash: HashBytes(raw), Size: int64(len(raw)), EOL: eol}, nil
}

// EncodeText restores the file's line-ending style.
func EncodeText(text, eol string) []byte {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if eol == "crlf" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return []byte(text)
}

// WriteAtomic replaces a file via a temp file in the same folder.
func WriteAtomic(full string, raw []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(full), ".lykos-save-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if _, err := temp.Write(raw); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, full)
}

// RequireParent refuses targets whose folder does not exist.
func RequireParent(t Target) error {
	info, err := os.Stat(filepath.Dir(t.Full))
	if err != nil || !info.IsDir() {
		return fail("Zielordner fehlt.")
	}
	return nil
}

// RequireAbsent refuses existing targets: nothing is overwritten.
func RequireAbsent(t Target) error {
	if _, err := os.Lstat(t.Full); err == nil {
		return fail(t.Relative + " existiert bereits. Nichts überschrieben.")
	}
	return nil
}

// CreateFile creates an empty file exclusively.
func CreateFile(t Target) error {
	file, err := os.OpenFile(t.Full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	return file.Close()
}

// CreateDir creates one folder.
func CreateDir(t Target) error { return os.Mkdir(t.Full, 0755) }

// CheckMove validates a rename/move without touching the filesystem.
func CheckMove(from, to Target) (os.FileInfo, error) {
	source, err := os.Lstat(from.Full)
	if err != nil {
		return nil, fail("Quelle fehlt.")
	}
	if source.IsDir() && Within(from.Full, to.Full) {
		return nil, fail("Ordner kann nicht in sich selbst verschoben werden.")
	}
	if err := RequireParent(to); err != nil {
		return nil, err
	}
	if target, err := os.Lstat(to.Full); err == nil && !os.SameFile(source, target) {
		return nil, fail(to.Relative + " existiert bereits. Nichts überschrieben.")
	}
	return source, nil
}

// Move renames a checked entry.
func Move(from, to Target) error { return os.Rename(from.Full, to.Full) }

// TrashTarget is where t goes when trashed under the given bucket name.
func TrashTarget(root string, t Target, bucket string) Target {
	parts := []string{TrashName, bucket, t.Name()}
	return Target{Full: filepath.Join(append([]string{root}, parts...)...), Relative: strings.Join(parts, "/"), Parts: parts}
}

// Trash moves t into its trash target, creating the bucket folder.
func Trash(t, trash Target) error {
	if err := os.MkdirAll(filepath.Dir(trash.Full), 0755); err != nil {
		return err
	}
	return os.Rename(t.Full, trash.Full)
}

// CheckExists refuses targets that are not there.
func CheckExists(t Target) error {
	if _, err := os.Lstat(t.Full); err != nil {
		return fail("Eintrag fehlt.")
	}
	return nil
}
