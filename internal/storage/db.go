package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"github.com/syberalexis/id-manager/internal/domain"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open connects to the configured database and, unless disabled, migrates the schema.
func Open(cfg Config) (*gorm.DB, error) {
	dialector, err := dialectorFor(cfg)
	if err != nil {
		return nil, err
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Warn),
		TranslateError: true, // map driver errors to gorm.ErrDuplicatedKey etc. across vendors
	})
	if err != nil {
		return nil, fmt.Errorf("connect %s: %w", cfg.Vendor, err)
	}
	if cfg.AutoMigrate {
		if err := db.AutoMigrate(
			&domain.Identifier{},
			&domain.BlockedPattern{},
			&domain.User{},
			&domain.APIToken{},
			&domain.Setting{},
		); err != nil {
			return nil, fmt.Errorf("migrate: %w", err)
		}
	}
	return db, nil
}

func dialectorFor(cfg Config) (gorm.Dialector, error) {
	switch cfg.Vendor {
	case SQLite:
		if dir := filepath.Dir(cfg.DSN); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create sqlite data dir: %w", err)
			}
		}
		// Foreign keys + busy timeout for safe concurrent file access.
		return sqlite.Open(cfg.DSN + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"), nil
	case Postgres:
		return postgres.Open(cfg.DSN), nil
	case MySQL:
		return mysql.Open(cfg.DSN), nil
	default:
		return nil, fmt.Errorf("unknown vendor %q", cfg.Vendor)
	}
}
