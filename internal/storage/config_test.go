package storage

import (
	"strings"
	"testing"
)

func envMap(m map[string]string) envFunc {
	return func(k string) string { return m[k] }
}

func TestDefaultsToSQLiteWhenNoURL(t *testing.T) {
	cfg, err := ResolveConfig(envMap(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Vendor != SQLite || cfg.DSN != defaultSQLitePath || !cfg.AutoMigrate {
		t.Errorf("got %+v", cfg)
	}
}

func TestPostgresURLWithInjectedCredentials(t *testing.T) {
	cfg, err := ResolveConfig(envMap(map[string]string{
		"IDM_DB_URL":      "postgres://db:5432/idmanager",
		"IDM_DB_USER":     "idm",
		"IDM_DB_PASSWORD": "secret",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Vendor != Postgres {
		t.Fatalf("vendor = %s", cfg.Vendor)
	}
	if !strings.Contains(cfg.DSN, "idm:secret@db:5432/idmanager") {
		t.Errorf("DSN = %s", cfg.DSN)
	}
}

func TestMySQLURLBuildsDriverDSN(t *testing.T) {
	cfg, err := ResolveConfig(envMap(map[string]string{
		"IDM_DB_URL":      "mysql://db:3306/idmanager",
		"IDM_DB_USER":     "idm",
		"IDM_DB_PASSWORD": "pw",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Vendor != MySQL || !strings.HasPrefix(cfg.DSN, "idm:pw@tcp(db:3306)/idmanager") {
		t.Errorf("got %+v", cfg)
	}
}

func TestDDLNoneDisablesAutoMigrate(t *testing.T) {
	cfg, _ := ResolveConfig(envMap(map[string]string{"IDM_DB_DDL": "none"}))
	if cfg.AutoMigrate {
		t.Error("auto-migrate should be off for IDM_DB_DDL=none")
	}
}

func TestUnsupportedURLIsRejected(t *testing.T) {
	if _, err := ResolveConfig(envMap(map[string]string{"IDM_DB_URL": "oracle://x"})); err == nil {
		t.Error("want error for unsupported URL")
	}
}
