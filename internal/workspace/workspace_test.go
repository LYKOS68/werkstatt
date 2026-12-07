package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func fixtureRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "Arbeits ordner ü")
	for _, dir := range []string{"src/inner", ".git", TrashName} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "src", "a.txt"), []byte("eins\r\nzwei\r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "B.md"), []byte("# b\n"), 0644); err != nil {
		t.Fatal(err)
	}
	return root
}

func mustResolve(t *testing.T, root, relative string) Target {
	t.Helper()
	target, err := Resolve(root, relative)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", relative, err)
	}
	return target
}

func TestCanonicalRootRefusesRelativeMissingFileAndPrivateOverlap(t *testing.T) {
	root := fixtureRoot(t)
	private := filepath.Join(root, "appdata")
	for _, bad := range []string{"", "relativ", filepath.Join(root, "fehlt"), filepath.Join(root, "B.md")} {
		if _, err := CanonicalRoot(bad, t.TempDir()); err == nil {
			t.Errorf("CanonicalRoot(%q) must fail", bad)
		}
	}
	if _, err := CanonicalRoot(root, private); err == nil {
		t.Error("root containing private data must fail")
	}
	if _, err := CanonicalRoot(root, t.TempDir()); err != nil {
		t.Errorf("valid root: %v", err)
	}
}

func TestResolveRefusesTraversalStreamsAndReservedNames(t *testing.T) {
	root := fixtureRoot(t)
	for _, bad := range []string{"../x", "src/../../x", "C:/Windows", "a.txt:stream", "a\x00b", "trailing.", "ordner /x", "src//..", "a*b"} {
		if _, err := Resolve(root, bad); err == nil {
			t.Errorf("Resolve(%q) must fail", bad)
		}
	}
	target := mustResolve(t, root, `src\a.txt`)
	if target.Relative != "src/a.txt" || target.Name() != "a.txt" {
		t.Errorf("target = %+v", target)
	}
	if !mustResolve(t, root, "").IsRoot() {
		t.Error("empty path is root")
	}
}

func TestMutableExcludesRootGitAndTrash(t *testing.T) {
	root := fixtureRoot(t)
	for relative, want := range map[string]bool{"": false, ".git/config": false, ".GIT": false, TrashName + "/x": false, "src/a.txt": true} {
		if got := Mutable(mustResolve(t, root, relative)); got != want {
			t.Errorf("Mutable(%q) = %v, want %v", relative, got, want)
		}
	}
}

func TestListSortsFoldersFirstAndHidesInternals(t *testing.T) {
	root := fixtureRoot(t)
	entries, err := List(mustResolve(t, root, ""))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Path != "src" || !entries[0].Dir || entries[1].Path != "B.md" || entries[1].Size != 4 {
		t.Fatalf("entries = %+v", entries)
	}
	inner, _ := List(mustResolve(t, root, "src"))
	if len(inner) != 2 || inner[0].Path != "src/inner" || inner[1].Path != "src/a.txt" {
		t.Fatalf("inner = %+v", inner)
	}
}

func TestDecodeEncodeRoundTripsLineEndings(t *testing.T) {
	text, err := DecodeText([]byte("eins\r\nzwei\r\n"))
	if err != nil || text.EOL != "crlf" || text.Text != "eins\nzwei\n" {
		t.Fatalf("decode = %+v, %v", text, err)
	}
	if got := string(EncodeText("a\nb\n", "crlf")); got != "a\r\nb\r\n" {
		t.Errorf("crlf encode = %q", got)
	}
	if got := string(EncodeText("a\r\nb\n", "lf")); got != "a\nb\n" {
		t.Errorf("lf encode = %q", got)
	}
	for _, bad := range [][]byte{{0, 1}, {0xff, 0xfe}} {
		if _, err := DecodeText(bad); err == nil {
			t.Errorf("DecodeText(%v) must fail", bad)
		}
	}
}

func TestWriteAtomicReplacesContentAndLeavesNoTempFile(t *testing.T) {
	root := fixtureRoot(t)
	target := mustResolve(t, root, "B.md")
	if err := WriteAtomic(target.Full, []byte("neu")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(target.Full)
	if string(raw) != "neu" {
		t.Fatalf("content = %q", raw)
	}
	matches, _ := filepath.Glob(filepath.Join(root, ".lykos-save-*"))
	if len(matches) != 0 {
		t.Fatalf("temp files left: %v", matches)
	}
}

func TestCreateNeverReplaces(t *testing.T) {
	root := fixtureRoot(t)
	if err := RequireAbsent(mustResolve(t, root, "B.md")); err == nil {
		t.Error("existing file must be refused")
	}
	if err := RequireParent(mustResolve(t, root, "fehlt/x.txt")); err == nil {
		t.Error("missing parent must be refused")
	}
	if err := CreateFile(mustResolve(t, root, "B.md")); err == nil {
		t.Error("exclusive create must fail on existing file")
	}
	if err := CreateDir(mustResolve(t, root, "docs")); err != nil {
		t.Fatal(err)
	}
}

func TestCheckMoveRefusesCollisionAndIntoSelfButAllowsCaseRename(t *testing.T) {
	root := fixtureRoot(t)
	if _, err := CheckMove(mustResolve(t, root, "src/a.txt"), mustResolve(t, root, "B.md")); err == nil {
		t.Error("collision must be refused")
	}
	if _, err := CheckMove(mustResolve(t, root, "src"), mustResolve(t, root, "src/inner/src")); err == nil {
		t.Error("move into self must be refused")
	}
	if _, err := CheckMove(mustResolve(t, root, "fehlt"), mustResolve(t, root, "x")); err == nil {
		t.Error("missing source must be refused")
	}
	from, to := mustResolve(t, root, "B.md"), mustResolve(t, root, "b.md")
	if _, err := CheckMove(from, to); err != nil {
		t.Fatalf("case-only rename: %v", err)
	}
	if err := Move(from, to); err != nil {
		t.Fatal(err)
	}
}

func TestTrashMovesIntoBucketAndKeepsContent(t *testing.T) {
	root := fixtureRoot(t)
	source := mustResolve(t, root, "src")
	trash := TrashTarget(root, source, "20261207-120000-abcd1234")
	if trash.Relative != TrashName+"/20261207-120000-abcd1234/src" {
		t.Fatalf("trash = %+v", trash)
	}
	if err := Trash(source, trash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(source.Full); !os.IsNotExist(err) {
		t.Error("source still present")
	}
	if _, err := os.Stat(filepath.Join(trash.Full, "a.txt")); err != nil {
		t.Errorf("trashed content missing: %v", err)
	}
}
