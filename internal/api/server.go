package api

import (
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/syberalexis/id-manager/internal/auth"
	"github.com/syberalexis/id-manager/internal/service"
	"github.com/syberalexis/id-manager/internal/settings"
)

const sessionCookie = "idm_session"

// Server holds the application services and HTTP configuration.
type Server struct {
	identifiers *service.IdentifierService
	blocklist   *service.BlocklistService
	users       *service.UserService
	tokens      *service.TokenService
	settings    *settings.Service
	signer      *auth.Signer
	now         func() time.Time

	cookieSecure bool
	sessionTTL   time.Duration
	staticFS     fs.FS
}

type Deps struct {
	Identifiers  *service.IdentifierService
	Blocklist    *service.BlocklistService
	Users        *service.UserService
	Tokens       *service.TokenService
	Settings     *settings.Service
	Signer       *auth.Signer
	Now          func() time.Time
	CookieSecure bool
	SessionTTL   time.Duration
	StaticFS     fs.FS
}

func NewServer(d Deps) *Server {
	return &Server{
		identifiers:  d.Identifiers,
		blocklist:    d.Blocklist,
		users:        d.Users,
		tokens:       d.Tokens,
		settings:     d.Settings,
		signer:       d.Signer,
		now:          d.Now,
		cookieSecure: d.CookieSecure,
		sessionTTL:   d.SessionTTL,
		staticFS:     d.StaticFS,
	}
}

// Handler builds the HTTP router: public auth, reader-level reads, admin-only writes, and the SPA.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	const reader = roleReader
	const operator = roleOperator
	const admin = roleAdmin

	// Public
	mux.HandleFunc("POST /api/auth/login", wrap(s.login))
	mux.HandleFunc("GET /api/auth/config", wrap(s.authConfig))
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Session (any authenticated identity)
	mux.HandleFunc("POST /api/auth/logout", s.guard(reader, s.logout))
	mux.HandleFunc("GET /api/auth/me", s.guard(reader, s.me))

	// Reads (reader or admin)
	mux.HandleFunc("GET /api/identifiers", s.guard(reader, s.listIdentifiers))
	mux.HandleFunc("GET /api/identifiers/{id}", s.guard(reader, s.getIdentifier))
	mux.HandleFunc("GET /api/blocklist", s.guard(reader, s.listBlocklist))

	// Identifier creation (operator or admin); deletion stays admin.
	mux.HandleFunc("POST /api/identifiers/generate", s.guard(operator, s.generate))
	mux.HandleFunc("POST /api/identifiers", s.guard(operator, s.addIdentifier))
	mux.HandleFunc("DELETE /api/identifiers/{id}", s.guard(admin, s.deleteIdentifier))

	// Blocklist writes (admin)
	mux.HandleFunc("POST /api/blocklist", s.guard(admin, s.addBlocklist))
	mux.HandleFunc("DELETE /api/blocklist/{id}", s.guard(admin, s.deleteBlocklist))

	// Users (admin)
	mux.HandleFunc("GET /api/users", s.guard(admin, s.listUsers))
	mux.HandleFunc("POST /api/users", s.guard(admin, s.createUser))
	mux.HandleFunc("PUT /api/users/{id}", s.guard(admin, s.updateUser))
	mux.HandleFunc("DELETE /api/users/{id}", s.guard(admin, s.deleteUser))

	// API tokens (admin)
	mux.HandleFunc("GET /api/tokens", s.guard(admin, s.listTokens))
	mux.HandleFunc("POST /api/tokens", s.guard(admin, s.createToken))
	mux.HandleFunc("DELETE /api/tokens/{id}", s.guard(admin, s.deleteToken))

	// Settings + AD import (admin)
	mux.HandleFunc("GET /api/settings", s.guard(admin, s.getSettings))
	mux.HandleFunc("PUT /api/settings", s.guard(admin, s.updateSettings))
	mux.HandleFunc("POST /api/ad/test", s.guard(admin, s.testAD))
	mux.HandleFunc("POST /api/ad/import", s.guard(admin, s.importAD))
	mux.HandleFunc("POST /api/ldap/test", s.guard(admin, s.testLDAP))

	if s.staticFS != nil {
		mux.Handle("GET /", spaHandler(s.staticFS))
	}
	return mux
}

// spaHandler serves static files and falls back to index.html for client-side routes.
func spaHandler(staticFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(staticFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(r.URL.Path, "/")
		if clean == "" {
			clean = "index.html"
		}
		if _, err := fs.Stat(staticFS, clean); err != nil {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}
