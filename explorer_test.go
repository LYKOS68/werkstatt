package main

import (
	"os"
	"path/filepath"
	"testing"
)

func newExplorerFixture(t *testing.T) (*testFixture, string) {
	t.Helper()
	fixture := newTestFixture(t)
	root := filepath.Join(t.TempDir(), "Arbeits ordner")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("eins\r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.app.SetWorkspace(root); err != nil {
		t.Fatalf("SetWorkspace: %v", err)
	}
	return fixture, root
}

func auditedTypes(t *testing.T, fixture *testFixture) map[string]bool {
	t.Helper()
	seen := map[string]bool{}
	for _, event := range storedEvents(t, fixture.core, EventQuery{Limit: maxEventLimit}) {
		seen[event.EventType+":"+event.Status] = true
	}
	return seen
}

func TestExplorerNeedsWorkspaceAndRefusesPrivateData(t *testing.T) {
	fixture := newTestFixture(t)
	_, err := fixture.app.ListDir("")
	requireUserError(t, err)
	_, err = fixture.app.SetWorkspace(fixture.directory)
	requireUserError(t, err)
	if !auditedTypes(t, fixture)["workspace_rejected:ERROR"] {
		t.Error("rejected workspace must be audited")
	}
}

func TestWorkspacePersistsAcrossCalls(t *testing.T) {
	fixture, root := newExplorerFixture(t)
	info, err := fixture.app.Workspace()
	if err != nil || info.Root != root || info.Missing {
		t.Fatalf("Workspace = %+v, %v", info, err)
	}
}

func TestWriteFileSavesWithLineEndingsAndRefusesStaleHash(t *testing.T) {
	fixture, root := newExplorerFixture(t)
	file, err := fixture.app.ReadFile("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.app.WriteFile(FileWriteInput{Path: "a.txt", Text: "eins\nzwei\n", BaseHash: file.Hash, EOL: file.EOL}); err != nil {
		t.Fatal(err)
	}
	_, err = fixture.app.WriteFile(FileWriteInput{Path: "a.txt", Text: "weg", BaseHash: file.Hash, EOL: "lf"})
	requireUserError(t, err)
	raw, _ := os.ReadFile(filepath.Join(root, "a.txt"))
	if string(raw) != "eins\r\nzwei\r\n" {
		t.Fatalf("raw = %q", raw)
	}
	seen := auditedTypes(t, fixture)
	if !seen["file_saved:OK"] || !seen["file_save_conflict:ERROR"] {
		t.Errorf("audit = %v", seen)
	}
	requireIntactChain(t, fixture.core)
}

func TestCreateMoveTrashAreAuditedAndProtectGit(t *testing.T) {
	fixture, root := newExplorerFixture(t)
	if _, err := fixture.app.CreateEntry(FileCreateInput{Path: "docs", Dir: true}); err != nil {
		t.Fatal(err)
	}
	_, err := fixture.app.CreateEntry(FileCreateInput{Path: "a.txt"})
	requireUserError(t, err)
	_, err = fixture.app.CreateEntry(FileCreateInput{Path: ".git/hooks"})
	requireUserError(t, err)
	if _, err := fixture.app.MoveEntry(FileMoveInput{From: "a.txt", To: "docs/a.txt"}); err != nil {
		t.Fatal(err)
	}
	trash, err := fixture.app.TrashEntry("docs")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(trash), "a.txt")); err != nil {
		t.Fatalf("trash content: %v", err)
	}
	seen := auditedTypes(t, fixture)
	for _, kind := range []string{"workspace_opened:OK", "file_created:OK", "file_create_rejected:ERROR", "file_moved:OK", "file_trashed:OK"} {
		if !seen[kind] {
			t.Errorf("missing audit %s", kind)
		}
	}
	requireIntactChain(t, fixture.core)
}
