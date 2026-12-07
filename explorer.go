package main

// Explorer bridge: thin Wails bindings over internal/workspace.
// Responsibility here is only: find the root, call one workspace operation,
// and audit every mutation as an event in the ledger chain.

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"lykos.local/mvp/internal/workspace"
)

const workspaceSettingKey = "workspace_root"

type WorkspaceInfo struct {
	Root    string `json:"root"`
	Missing bool   `json:"missing"`
}

type FileEntry struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Dir      bool   `json:"dir"`
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
}

type FileContent struct {
	Path string `json:"path"`
	Text string `json:"text"`
	Hash string `json:"hash"`
	Size int64  `json:"size"`
	EOL  string `json:"eol"`
}

type FileWriteInput struct {
	Path     string `json:"path"`
	Text     string `json:"text"`
	BaseHash string `json:"base_hash"`
	EOL      string `json:"eol"`
}

type FileCreateInput struct {
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
}

type FileMoveInput struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// userMessage extracts a showable message from a workspace error.
func userMessage(err error) (string, bool) {
	var failure *workspace.Error
	if errors.As(err, &failure) {
		return failure.Message, true
	}
	return "", false
}

// asUserError turns workspace errors into bridge validation errors.
func asUserError(err error) error {
	if message, ok := userMessage(err); ok {
		return userError{message}
	}
	return err
}

// reject audits a refused mutation and returns it as a validation error.
func (a *App) reject(eventType, action string, err error) error {
	message, ok := userMessage(err)
	if !ok {
		message = "ungültiger oder geschützter Pfad."
	}
	return a.core.rejectAction(eventType, action+" abgewiesen: "+message)
}

// audit performs one filesystem change and records it in the same confirmed step.
func (a *App) audit(eventType, message string, change func() error) error {
	_, err := a.core.confirm(eventType, message, func(*sql.Tx) error { return change() })
	return err
}

// storedWorkspace reads the persisted root ("" when none).
func (a *App) storedWorkspace() (string, error) {
	var root string
	err := a.core.transact(func(tx *sql.Tx) error {
		err := tx.QueryRow("SELECT value FROM settings WHERE key=?", workspaceSettingKey).Scan(&root)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	return root, err
}

// workspaceRoot returns the validated active root.
func (a *App) workspaceRoot() (string, error) {
	root, err := a.storedWorkspace()
	if err != nil {
		return "", err
	}
	if root == "" {
		return "", userError{"Noch kein Arbeitsordner geöffnet."}
	}
	root, err = workspace.CanonicalRoot(root, filepath.Dir(a.core.dataPath))
	return root, asUserError(err)
}

// resolve maps a relative path inside the active root.
func (a *App) resolve(relative string) (string, workspace.Target, error) {
	root, err := a.workspaceRoot()
	if err != nil {
		return "", workspace.Target{}, err
	}
	target, err := workspace.Resolve(root, relative)
	return root, target, err
}

// mutable resolves a path that may be changed; refusals are audited.
func (a *App) mutable(relative, eventType, action string) (string, workspace.Target, error) {
	root, target, err := a.resolve(relative)
	if err == nil && !workspace.Mutable(target) {
		err = errors.New("protected")
	}
	if err != nil {
		return "", workspace.Target{}, a.reject(eventType, action, err)
	}
	return root, target, nil
}

func toFileEntry(entry workspace.Entry) FileEntry {
	return FileEntry{Name: entry.Name, Path: entry.Path, Dir: entry.Dir, Size: entry.Size, Modified: timestamp(entry.Modified)}
}

func toFileContent(path string, text workspace.Text) FileContent {
	return FileContent{Path: path, Text: text.Text, Hash: text.Hash, Size: text.Size, EOL: text.EOL}
}

// Workspace reports the stored root and whether it is still usable.
func (a *App) Workspace() (WorkspaceInfo, error) {
	root, err := a.storedWorkspace()
	if err != nil || root == "" {
		return WorkspaceInfo{Root: root}, err
	}
	_, err = workspace.CanonicalRoot(root, filepath.Dir(a.core.dataPath))
	return WorkspaceInfo{Root: root, Missing: err != nil}, nil
}

// SetWorkspace validates, persists and audits a new root.
func (a *App) SetWorkspace(path string) (WorkspaceInfo, error) {
	root, err := workspace.CanonicalRoot(path, filepath.Dir(a.core.dataPath))
	if err != nil {
		if _, ok := userMessage(err); ok {
			return WorkspaceInfo{}, a.reject("workspace_rejected", "Arbeitsordner", err)
		}
		return WorkspaceInfo{}, err
	}
	_, err = a.core.confirm("workspace_opened", "Arbeitsordner geöffnet: "+root, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", workspaceSettingKey, root)
		return err
	})
	return WorkspaceInfo{Root: root}, err
}

// PickWorkspace opens the native folder dialog; cancel keeps the current root.
func (a *App) PickWorkspace() (WorkspaceInfo, error) {
	if a.ctx == nil {
		return WorkspaceInfo{}, userError{"Ordnerauswahl nur im Desktopfenster verfügbar."}
	}
	current, _ := a.storedWorkspace()
	chosen, err := wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{Title: "Arbeitsordner öffnen", DefaultDirectory: current})
	if err != nil {
		return WorkspaceInfo{}, err
	}
	if chosen == "" {
		return a.Workspace()
	}
	return a.SetWorkspace(chosen)
}

// ListDir lists one folder of the active root.
func (a *App) ListDir(relative string) ([]FileEntry, error) {
	_, target, err := a.resolve(relative)
	if err != nil {
		return nil, asUserError(err)
	}
	entries, err := workspace.List(target)
	if err != nil {
		return nil, asUserError(err)
	}
	result := make([]FileEntry, len(entries))
	for i, entry := range entries {
		result[i] = toFileEntry(entry)
	}
	return result, nil
}

// ReadFile opens one text file for the editor.
func (a *App) ReadFile(relative string) (FileContent, error) {
	_, target, err := a.resolve(relative)
	if err == nil && target.IsRoot() {
		err = userError{"Kein Dateipfad angegeben."}
	}
	if err != nil {
		return FileContent{}, asUserError(err)
	}
	text, err := workspace.ReadText(target)
	return toFileContent(target.Relative, text), asUserError(err)
}

// WriteFile saves editor text only if the file still matches the hash it was opened with.
func (a *App) WriteFile(input FileWriteInput) (FileContent, error) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	_, target, err := a.mutable(input.Path, "file_save_rejected", "Speichern")
	if err != nil {
		return FileContent{}, err
	}
	current, err := workspace.ReadText(target)
	if err != nil {
		return FileContent{}, asUserError(err)
	}
	if input.BaseHash != current.Hash {
		return FileContent{}, a.core.rejectAction("file_save_conflict", "Speichern abgewiesen: "+target.Relative+" wurde außerhalb des Editors geändert. Nichts überschrieben.")
	}
	raw := workspace.EncodeText(input.Text, input.EOL)
	if int64(len(raw)) > workspace.MaxBytes {
		return FileContent{}, a.core.rejectAction("file_save_rejected", "Speichern abgewiesen: Inhalt größer als 2 MiB.")
	}
	next := workspace.HashBytes(raw)
	if next == current.Hash {
		return toFileContent(target.Relative, current), nil
	}
	message := fmt.Sprintf("Datei gespeichert: %s · %d → %d Bytes · sha256 %s → %s", target.Relative, current.Size, len(raw), current.Hash[:12], next[:12])
	if err := a.audit("file_saved", message, func() error { return workspace.WriteAtomic(target.Full, raw) }); err != nil {
		return FileContent{}, err
	}
	return a.ReadFile(target.Relative)
}

// CreateEntry creates an empty file or folder; existing targets are refused.
func (a *App) CreateEntry(input FileCreateInput) (FileEntry, error) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	_, target, err := a.mutable(input.Path, "file_create_rejected", "Anlegen")
	if err != nil {
		return FileEntry{}, err
	}
	if err := workspace.RequireParent(target); err != nil {
		return FileEntry{}, a.reject("file_create_rejected", "Anlegen", err)
	}
	if err := workspace.RequireAbsent(target); err != nil {
		return FileEntry{}, a.reject("file_create_rejected", "Anlegen", err)
	}
	kind, create := "Datei", workspace.CreateFile
	if input.Dir {
		kind, create = "Ordner", workspace.CreateDir
	}
	if err := a.audit("file_created", kind+" angelegt: "+target.Relative, func() error { return create(target) }); err != nil {
		return FileEntry{}, err
	}
	return FileEntry{Name: target.Name(), Path: target.Relative, Dir: input.Dir, Modified: timestamp(a.core.clock())}, nil
}

// MoveEntry renames or moves; an existing target is never replaced.
func (a *App) MoveEntry(input FileMoveInput) (FileEntry, error) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	_, from, err := a.mutable(input.From, "file_move_rejected", "Verschieben")
	if err != nil {
		return FileEntry{}, err
	}
	_, to, err := a.mutable(input.To, "file_move_rejected", "Verschieben")
	if err != nil {
		return FileEntry{}, err
	}
	source, err := workspace.CheckMove(from, to)
	if err != nil {
		return FileEntry{}, a.reject("file_move_rejected", "Verschieben", err)
	}
	if err := a.audit("file_moved", "Verschoben: "+from.Relative+" → "+to.Relative, func() error { return workspace.Move(from, to) }); err != nil {
		return FileEntry{}, err
	}
	entry := FileEntry{Name: to.Name(), Path: to.Relative, Dir: source.IsDir(), Modified: timestamp(source.ModTime())}
	if !entry.Dir {
		entry.Size = source.Size()
	}
	return entry, nil
}

// TrashEntry moves an entry into <root>/.lykos-papierkorb/<stamp>/; nothing is hard-deleted.
func (a *App) TrashEntry(relative string) (string, error) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	root, target, err := a.mutable(relative, "file_trash_rejected", "Löschen")
	if err != nil {
		return "", err
	}
	if err := workspace.CheckExists(target); err != nil {
		return "", a.reject("file_trash_rejected", "Löschen", err)
	}
	id, err := a.core.id()
	if err != nil {
		return "", err
	}
	trash := workspace.TrashTarget(root, target, a.core.clock().UTC().Format("20060102-150405")+"-"+id[:8])
	if err := a.audit("file_trashed", "In Papierkorb verschoben: "+target.Relative+" → "+trash.Relative, func() error { return workspace.Trash(target, trash) }); err != nil {
		return "", err
	}
	return trash.Relative, nil
}
