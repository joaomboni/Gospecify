package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSaveRoundtrip(t *testing.T) {
	dir := t.TempDir()
	SetConfigDirForTests(dir)
	t.Cleanup(ResetConfigDirForTests)

	cfg := UserConfig{Lang: "pt"}
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Lang != "pt" {
		t.Fatalf("got lang %q", loaded.Lang)
	}
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	SetConfigDirForTests(dir)
	t.Cleanup(ResetConfigDirForTests)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Lang != "" {
		t.Fatalf("expected empty, got %q", cfg.Lang)
	}
}

func TestConfigFilePathOverride(t *testing.T) {
	dir := t.TempDir()
	SetConfigDirForTests(dir)
	t.Cleanup(ResetConfigDirForTests)

	path, err := ConfigFilePath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "config.toml")
	if path != want {
		t.Fatalf("got %s want %s", path, want)
	}
	if _, err := os.Stat(filepath.Dir(path)); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
