package state

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// FileEntry records the Drive file ID for a synced local file.
type FileEntry struct {
	DriveFileID string `json:"drive_file_id"`
}

// State maps a local filename (base name, e.g. "notes.md") to its Drive entry.
type State map[string]FileEntry

// statePath returns the path to sync-state.json for the given profile.
func statePath(profile string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "md2g", profile, "sync-state.json"), nil
}

// Load reads the sync state for the given profile from disk.
// Returns an empty State (not an error) if the file does not exist yet.
func Load(profile string) (State, error) {
	path, err := statePath(profile)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return State{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var s State
	if err := json.NewDecoder(f).Decode(&s); err != nil {
		return nil, err
	}
	return s, nil
}

// Save writes the sync state for the given profile to disk.
func Save(profile string, s State) error {
	path, err := statePath(profile)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(s)
}
