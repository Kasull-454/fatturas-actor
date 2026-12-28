package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigra(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("APPDATA", cfg)
	old := filepath.Join(cfg, vecchioID)
	if err := os.MkdirAll(filepath.Join(old, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "settings.json"), []byte(`{"cartella":"/fatture"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st := &Store{}
	if err := st.Migra(); err != nil {
		t.Fatal(err)
	}
	s, err := st.Load()
	if err != nil || s.Cartella != "/fatture" {
		t.Fatalf("%+v %v", s, err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Error("la vecchia c'è ancora")
	}
	if _, err := os.Stat(st.DemoDir()); err == nil {
		t.Error("la demo vecchia c'è ancora")
	}
	if err := st.Migra(); err != nil { // la seconda volta niente
		t.Fatal(err)
	}
}
