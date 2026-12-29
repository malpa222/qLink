package config

import (
	"errors"
	"os"
	"testing"
)

func TestInit(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := Init(); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Scopes) != 0 {
		t.Fatalf("unexpected default scopes: %v", cfg.Scopes)
	}

	const existing = "scopes: {api: {}}"
	if err := os.WriteFile(Filename, []byte(existing), 0600); err != nil {
		t.Fatal(err)
	}

	if err := Init(); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing file error, got %v", err)
	}

	data, err := os.ReadFile(Filename)
	if err != nil || string(data) != existing {
		t.Fatalf("existing configuration changed: %q, %v", data, err)
	}
}

func TestLogicalScopes(t *testing.T) {
	t.Chdir(t.TempDir())

	const definitions = `scopes:
  global:
    description: Shared conventions
  api:
    patterns: ["[", "../anything"]
`

	if err := os.WriteFile(Filename, []byte(definitions), 0600); err != nil {
		t.Fatal(err)
	}

	if err := ValidateScopes([]string{"api", "global"}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateScopes([]string{"api", "unknown"}); err == nil {
		t.Fatal("accepted an unknown scope")
	}
}

func TestInvalidConfig(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := os.WriteFile(Filename, []byte("scopes: {api: {typo: true}}"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(); err == nil {
		t.Fatal("accepted an unknown YAML field")
	}

	if err := ValidateScopes(nil); err != nil {
		t.Fatalf("unscoped operation required configuration: %v", err)
	}
}
