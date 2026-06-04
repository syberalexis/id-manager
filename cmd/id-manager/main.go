package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log/slog"
	mrand "math/rand"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/syberalexis/id-manager/internal/api"
	"github.com/syberalexis/id-manager/internal/auth"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/generation"
	"github.com/syberalexis/id-manager/internal/secret"
	"github.com/syberalexis/id-manager/internal/service"
	"github.com/syberalexis/id-manager/internal/settings"
	"github.com/syberalexis/id-manager/internal/storage"
	"github.com/syberalexis/id-manager/web"
)

const (
	defaultPort = 7070
	sessionTTL  = 12 * time.Hour
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	setupLogging()
	cfg, err := storage.ResolveConfig(os.Getenv)
	if err != nil {
		return err
	}
	db, err := storage.Open(cfg)
	if err != nil {
		return err
	}
	slog.Info("database ready", "vendor", cfg.Vendor)

	// Repositories
	identifierRepo := storage.NewIdentifierRepository(db)
	blockedRepo := storage.NewBlockedPatternRepository(db)
	userRepo := storage.NewUserRepository(db)
	tokenRepo := storage.NewTokenRepository(db)
	settingRepo := storage.NewSettingRepository(db)

	// Settings (seed from config file + env, then DB is authoritative). Secret values (directory
	// bind passwords) are encrypted at rest with a key derived from the environment.
	cipher, err := secret.New(encryptionKey())
	if err != nil {
		return err
	}
	settingsSvc, err := settings.New(settingRepo, cipher)
	if err != nil {
		return err
	}
	if err := settingsSvc.Seed(settingsOverrides()); err != nil {
		return err
	}

	// Services
	now := time.Now
	blocklistSvc, err := service.NewBlocklistService(blockedRepo)
	if err != nil {
		return err
	}
	generator := generation.NewGenerator(generation.NewPatternRenderer(seededSource()))
	identifierSvc := service.NewIdentifierService(generator, identifierRepo, blocklistSvc, settingsSvc, now)
	userSvc := service.NewUserService(userRepo, now)
	tokenSvc := service.NewTokenService(tokenRepo, now)

	if err := seedAdmin(userSvc); err != nil {
		return err
	}

	signer := auth.NewSigner(sessionSecret())
	staticFS, err := web.DistFS()
	if err != nil {
		return err
	}

	server := api.NewServer(api.Deps{
		Identifiers:  identifierSvc,
		Blocklist:    blocklistSvc,
		Users:        userSvc,
		Tokens:       tokenSvc,
		Settings:     settingsSvc,
		Signer:       signer,
		Now:          now,
		CookieSecure: os.Getenv("IDM_COOKIE_SECURE") == "true",
		SessionTTL:   sessionTTL,
		StaticFS:     staticFS,
	})

	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(port()),
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("id-manager listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return nil
}

// seedAdmin creates the first admin when the database has no users yet. Credentials come from
// IDM_ADMIN_EMAIL / IDM_ADMIN_PASSWORD; absent those, a random password is generated and logged.
func seedAdmin(users *service.UserService) error {
	email := os.Getenv("IDM_ADMIN_EMAIL")
	password := os.Getenv("IDM_ADMIN_PASSWORD")
	generated := false
	if email == "" {
		email = "admin@local"
	}
	if password == "" {
		password = randomPassword()
		generated = true
	}
	created, err := users.EnsureSeedAdmin(email, password)
	if err != nil {
		return err
	}
	if created && generated {
		slog.Warn("seeded initial admin with a generated password — change it after login",
			"email", email, "password", password)
	} else if created {
		slog.Info("seeded initial admin", "email", email)
	}
	return nil
}

// settingsOverrides collects setting seeds from an optional JSON file (IDM_CONFIG_FILE) and the
// environment; environment values win over the file.
func settingsOverrides() map[string]string {
	out := map[string]string{}
	if path := os.Getenv("IDM_CONFIG_FILE"); path != "" {
		if data, err := os.ReadFile(path); err != nil {
			slog.Warn("could not read IDM_CONFIG_FILE", "path", path, "err", err)
		} else {
			var fromFile map[string]string
			if err := json.Unmarshal(data, &fromFile); err != nil {
				slog.Warn("invalid IDM_CONFIG_FILE (expected a JSON object of settings)", "err", err)
			} else {
				for k, v := range fromFile {
					out[k] = v
				}
			}
		}
	}
	envMap := map[string]string{
		domain.SettingAssociationEnabled: os.Getenv("IDM_ASSOCIATION_ENABLED"),
		domain.SettingADURL:              os.Getenv("IDM_AD_URL"),
		domain.SettingADBindDN:           os.Getenv("IDM_AD_BIND_DN"),
		domain.SettingADBindPassword:     os.Getenv("IDM_AD_BIND_PASSWORD"),
		domain.SettingADBaseDN:           os.Getenv("IDM_AD_BASE_DN"),
		domain.SettingADFilter:           os.Getenv("IDM_AD_FILTER"),
		domain.SettingADAttribute:        os.Getenv("IDM_AD_ATTRIBUTE"),
		domain.SettingADFirstNameAttr:    os.Getenv("IDM_AD_FIRSTNAME_ATTR"),
		domain.SettingADLastNameAttr:     os.Getenv("IDM_AD_LASTNAME_ATTR"),
		domain.SettingLDAPLoginEnabled:   os.Getenv("IDM_LDAP_LOGIN_ENABLED"),
		domain.SettingLDAPURL:            os.Getenv("IDM_LDAP_URL"),
		domain.SettingLDAPStartTLS:       os.Getenv("IDM_LDAP_STARTTLS"),
		domain.SettingLDAPBindDN:         os.Getenv("IDM_LDAP_BIND_DN"),
		domain.SettingLDAPBindPassword:   os.Getenv("IDM_LDAP_BIND_PASSWORD"),
		domain.SettingLDAPBaseDN:         os.Getenv("IDM_LDAP_BASE_DN"),
		domain.SettingLDAPUserAttr:       os.Getenv("IDM_LDAP_USER_ATTR"),
		domain.SettingLDAPAdminGroup:     os.Getenv("IDM_LDAP_ADMIN_GROUP"),
		domain.SettingLDAPOperatorGroup:  os.Getenv("IDM_LDAP_OPERATOR_GROUP"),
		domain.SettingLDAPReaderGroup:    os.Getenv("IDM_LDAP_READER_GROUP"),
	}
	for k, v := range envMap {
		if v != "" {
			out[k] = v
		}
	}
	return out
}

// setupLogging sets the global log level from IDM_LOG_LEVEL (debug|info|warn|error); IDM_DEBUG=true
// is a shortcut for debug. Debug level traces the LDAP/AD exchange (search filters, entry counts,
// group membership) to diagnose connection issues — never passwords.
func setupLogging() {
	level := slog.LevelInfo
	switch strings.ToLower(os.Getenv("IDM_LOG_LEVEL")) {
	case "debug":
		level = slog.LevelDebug
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	if os.Getenv("IDM_DEBUG") == "true" {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
	if level == slog.LevelDebug {
		slog.Debug("debug logging enabled")
	}
}

func port() int {
	if v := os.Getenv("IDM_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			return p
		}
		slog.Warn("invalid IDM_PORT, using default", "value", v)
	}
	return defaultPort
}

// sessionSecret returns the HMAC key for session cookies. Without IDM_SESSION_SECRET a random key is
// generated, so sessions do not survive a restart.
func sessionSecret() []byte {
	if v := os.Getenv("IDM_SESSION_SECRET"); v != "" {
		return []byte(v)
	}
	slog.Warn("IDM_SESSION_SECRET not set — generating an ephemeral key; sessions reset on restart")
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	return buf
}

// encryptionKey returns the key used to encrypt secret settings at rest. It prefers a dedicated
// IDM_SECRET_KEY, falls back to a value namespaced from IDM_SESSION_SECRET, and warns when neither
// is set (an ephemeral key means stored bind passwords can't be decrypted after a restart).
func encryptionKey() []byte {
	if v := os.Getenv("IDM_SECRET_KEY"); v != "" {
		return []byte(v)
	}
	if v := os.Getenv("IDM_SESSION_SECRET"); v != "" {
		return []byte("idm-secret:" + v)
	}
	slog.Warn("no IDM_SECRET_KEY/IDM_SESSION_SECRET — directory bind passwords can't be decrypted after restart")
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	return buf
}

func randomPassword() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "change-me-now"
	}
	const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	out := make([]byte, len(buf))
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out)
}

// seededSource returns a math/rand source seeded from crypto/rand for non-reproducible patterns.
func seededSource() mrand.Source {
	var seed [8]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return mrand.NewSource(time.Now().UnixNano())
	}
	return mrand.NewSource(int64(binary.LittleEndian.Uint64(seed[:])))
}
