package state

import (
	"os"
	"testing"
)

// redirectConfig points os.UserConfigDir() at a temp directory for the
// duration of the test and restores the original value on cleanup.
func redirectConfig(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	orig := os.Getenv("XDG_CONFIG_HOME")
	os.Setenv("XDG_CONFIG_HOME", tmp)
	t.Cleanup(func() { os.Setenv("XDG_CONFIG_HOME", orig) })
}

func TestLoad_missingFile(t *testing.T) {
	redirectConfig(t)
	s, err := Load("default")
	if err != nil {
		t.Fatalf("expected no error for missing state file, got: %v", err)
	}
	if len(s) != 0 {
		t.Errorf("expected empty state, got %v", s)
	}
}

func TestSaveLoad_roundtrip(t *testing.T) {
	redirectConfig(t)

	in := State{
		"notes.md": {DriveFileID: "abc123"},
		"ideas.md": {DriveFileID: "def456"},
	}

	if err := Save("default", in); err != nil {
		t.Fatalf("Save: %v", err)
	}

	out, err := Load("default")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if len(out) != len(in) {
		t.Fatalf("expected %d entries, got %d", len(in), len(out))
	}
	for k, v := range in {
		got, ok := out[k]
		if !ok {
			t.Errorf("missing key %q", k)
		} else if got.DriveFileID != v.DriveFileID {
			t.Errorf("key %q: expected DriveFileID %q, got %q", k, v.DriveFileID, got.DriveFileID)
		}
	}
}

func TestSaveLoad_emptyState(t *testing.T) {
	redirectConfig(t)

	if err := Save("default", State{}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	s, err := Load("default")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(s) != 0 {
		t.Errorf("expected empty state after saving empty, got %v", s)
	}
}

func TestSaveLoad_multipleProfiles(t *testing.T) {
	redirectConfig(t)

	Save("work", State{"a.md": {DriveFileID: "111"}})
	Save("personal", State{"b.md": {DriveFileID: "222"}})

	work, _ := Load("work")
	personal, _ := Load("personal")

	if work["a.md"].DriveFileID != "111" {
		t.Error("wrong entry in work profile")
	}
	if personal["b.md"].DriveFileID != "222" {
		t.Error("wrong entry in personal profile")
	}
	if _, ok := work["b.md"]; ok {
		t.Error("profiles are not isolated: work contains personal entry")
	}
}

func TestLoad_corruptJSON(t *testing.T) {
	redirectConfig(t)

	// Write a corrupt state file directly.
	path, _ := statePath("default")
	os.MkdirAll(path[:len(path)-len("/sync-state.json")], 0700)
	os.WriteFile(path, []byte("{not valid json"), 0600)

	_, err := Load("default")
	if err == nil {
		t.Error("expected error for corrupt JSON, got nil")
	}
}

func TestSave_updatesExistingEntry(t *testing.T) {
	redirectConfig(t)

	Save("default", State{"notes.md": {DriveFileID: "old-id"}})
	Save("default", State{"notes.md": {DriveFileID: "new-id"}})

	s, _ := Load("default")
	if s["notes.md"].DriveFileID != "new-id" {
		t.Errorf("expected new-id, got %q", s["notes.md"].DriveFileID)
	}
}
