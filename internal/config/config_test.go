package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultDBPath(t *testing.T) {
	p := DefaultDBPath()
	if !strings.HasSuffix(p, filepath.Join("Documents", "lsql.db")) {
		t.Fatalf("expected DefaultDBPath to end with Documents/lsql.db, got %q", p)
	}
}

func TestSaveLoadAndExists(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	exists, err := Exists(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error checking non-existent config: %v", err)
	}
	if exists {
		t.Fatalf("expected config to not exist yet")
	}

	input := &Config{
		DBPath: filepath.Join(tmpDir, "my_finances.db"),
		Theme:  "",
	}
	if err := Save(input, cfgPath); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	exists, err = Exists(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error checking existing config: %v", err)
	}
	if !exists {
		t.Fatalf("expected config to exist after Save")
	}

	loaded, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	if loaded.DBPath != input.DBPath {
		t.Errorf("expected DBPath %q, got %q", input.DBPath, loaded.DBPath)
	}
	if loaded.Theme != DefaultTheme {
		t.Errorf("expected default theme %q, got %q", DefaultTheme, loaded.Theme)
	}
}

func TestExpandPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no user home dir available")
	}
	got := ExpandPath("~/Documents/lsql.db")
	want := filepath.Join(home, "Documents", "lsql.db")
	if got != want {
		t.Errorf("ExpandPath(~/Documents/lsql.db) = %q, want %q", got, want)
	}
}
