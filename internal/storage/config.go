package storage

import (
	"fmt"
	"net/url"
	"strings"
)

// Vendor is the database engine in use.
type Vendor string

const (
	SQLite   Vendor = "sqlite"
	Postgres Vendor = "postgres"
	MySQL    Vendor = "mysql"
)

const defaultSQLitePath = "./data/idmanager.db"

// Config is the resolved database connection, derived from the environment.
type Config struct {
	Vendor      Vendor
	DSN         string
	AutoMigrate bool
}

// envFunc reads an environment variable (so it can be faked in tests).
type envFunc func(string) string

// ResolveConfig builds the connection config from the environment. With no IDM_DB_URL the app uses
// an embedded SQLite file database; a postgres:// or mysql:// URL switches to an external database.
// IDM_DB_USER and IDM_DB_PASSWORD are injected when the URL omits credentials.
//
// Recognised variables: IDM_DB_URL, IDM_DB_USER, IDM_DB_PASSWORD, IDM_DB_DDL
// (none/validate disable auto-migration; default migrates the schema).
func ResolveConfig(env envFunc) (Config, error) {
	raw := strings.TrimSpace(env("IDM_DB_URL"))
	ddl := orDefault(strings.TrimSpace(env("IDM_DB_DDL")), "update")
	autoMigrate := ddl != "none" && ddl != "validate"
	user := strings.TrimSpace(env("IDM_DB_USER"))
	password := env("IDM_DB_PASSWORD")

	if raw == "" {
		return Config{Vendor: SQLite, DSN: defaultSQLitePath, AutoMigrate: autoMigrate}, nil
	}

	switch {
	case strings.HasPrefix(raw, "postgres://"), strings.HasPrefix(raw, "postgresql://"):
		dsn, err := pgDSN(raw, user, password)
		if err != nil {
			return Config{}, err
		}
		return Config{Vendor: Postgres, DSN: dsn, AutoMigrate: autoMigrate}, nil
	case strings.HasPrefix(raw, "mysql://"):
		dsn, err := mysqlDSN(raw, user, password)
		if err != nil {
			return Config{}, err
		}
		return Config{Vendor: MySQL, DSN: dsn, AutoMigrate: autoMigrate}, nil
	case strings.HasPrefix(raw, "sqlite:"), strings.HasPrefix(raw, "file:"):
		path := raw[strings.IndexByte(raw, ':')+1:]
		return Config{Vendor: SQLite, DSN: orDefault(path, defaultSQLitePath), AutoMigrate: autoMigrate}, nil
	default:
		return Config{}, fmt.Errorf(
			"unsupported IDM_DB_URL: %s (expected postgres://, mysql:// or sqlite:)", raw)
	}
}

// pgDSN returns a URL-form DSN accepted by the pgx-backed gorm driver, injecting credentials when
// the URL has none.
func pgDSN(raw, user, password string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid postgres URL: %w", err)
	}
	u.Scheme = "postgres"
	if u.User == nil && user != "" {
		u.User = url.UserPassword(user, password)
	}
	if u.Query().Get("sslmode") == "" {
		q := u.Query()
		q.Set("sslmode", "disable")
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

// mysqlDSN converts a mysql:// URL into the go-sql-driver DSN: user:pass@tcp(host:port)/db.
func mysqlDSN(raw, user, password string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid mysql URL: %w", err)
	}
	if u.User != nil {
		user = u.User.Username()
		if p, ok := u.User.Password(); ok {
			password = p
		}
	}
	host := u.Host
	if host == "" {
		host = "localhost:3306"
	}
	db := strings.TrimPrefix(u.Path, "/")
	cred := user
	if password != "" {
		cred = user + ":" + password
	}
	return fmt.Sprintf("%s@tcp(%s)/%s?parseTime=true&charset=utf8mb4&loc=UTC", cred, host, db), nil
}

func orDefault(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
