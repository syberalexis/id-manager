# CLAUDE.md — id-manager (Go)

> Complète mes préférences globales (`~/.claude/CLAUDE.md`).
> Décrit **ce projet** : stack, conventions, commandes.

## Vue d'ensemble

- **But** : générateur et gestionnaire d'identifiants
- **Statut** : dev actif
- **Tout-en-un** : API REST + UI React embarquée, un seul binaire / conteneur

## Stack technique

- Langage : Go (toolchain 1.25, imposée par go-ldap)
- Web : `net/http` (routeur stdlib), pas de framework
- ORM : GORM (drivers sqlite pur-Go / postgres / mysql)
- Frontend : React + TypeScript (Vite), embarqué via `go:embed` (`web/dist`)
- DB : SQLite embarqué (défaut), PostgreSQL ou MySQL externe — choisi au runtime
- Génération regex aléatoire : `github.com/zach-klippenstein/goregen`
- Auth : bcrypt (`golang.org/x/crypto`), cookies de session signés HMAC, tokens API SHA-256
- AD : `github.com/go-ldap/ldap/v3`
- Déploiement : Docker (image statique, CGO désactivé)

## Structure

```
cmd/id-manager/   # main : câblage, seed admin, secret de session, arrêt gracieux
internal/
  domain/         # entités + GenerationSpec (interface fermée), User, APIToken, Setting, Role
  generation/     # combinations, normalizer, namepattern, pattern (regex), generator
  storage/        # config DB, ouverture GORM, repositories
  service/        # IdentifierService, BlocklistService, UserService, TokenService
  settings/       # paramètres en base, accesseurs typés, seed env/fichier
  secret/         # chiffrement AES-256-GCM des secrets de settings (bind passwords)
  auth/           # bcrypt, tokens, signature de session
  ad/             # LDAP / Active Directory : import d'entrées + auth login (mapping groupe→rôle)
  api/            # server, middleware (guard par rôle), handlers, DTOs
  apperr/         # erreurs typées (Kind → status HTTP)
web/              # SPA React (Vite)
```

## Commandes

```bash
make build      # build UI React + binaire Go (UI embarquée)
make run        # build + run sur :7070 (SQLite ./data)
make test       # go test ./...
make vet        # go vet
make fmt        # gofmt -w .
make docker     # image conteneur tout-en-un

# Dev hot-reload
go run ./cmd/id-manager
cd web && npm run dev    # proxy /api → :7070
```

## Conventions

- Erreurs métier traversant les couches : `*apperr.Error` (Kind mappé au status par l'API).
  Les couches retournent `error`; seul `api/http.go` mappe vers le HTTP.
- Repos : un type par agrégat, GORM avec `TranslateError` pour détecter les doublons
  (`gorm.ErrDuplicatedKey`) de façon cross-vendor.
- Auth : `s.guard(min Role, handler)` résout l'identité (Bearer token OU cookie) et vérifie le rôle.
  `admin` satisfait toute exigence ; `reader` ne passe que les routes `reader`.
- Rôles ordonnés `reader < operator < admin` (`Role.Rank()`). `guard(min)` compare les rangs.
- Accès : `GET` identifiants/exclusions = reader+ ; génération/ajout d'identifiants = operator+ ;
  suppression, exclusions, users, tokens, settings, import = admin.
- Login LDAP (optionnel) : tenté avant l'auth locale, repli sur la base si échec/injoignable.
  Rôle déduit du groupe (admin prioritaire) ; compte local créé à la volée (`EnsureExternal`,
  mot de passe local inutilisable), aucune synchro.
- Settings autoritaires en DB après écriture ; seedés au démarrage par env/`IDM_CONFIG_FILE`.
  Les bind passwords sont chiffrés au repos (`internal/secret`, AES-256-GCM) et masqués (`********`)
  dans l'API — ne jamais les renvoyer en clair.
- Frontend Import modulaire : `web/src/imports/` (registry + un composant par source). Ajouter une
  source = un module + une entrée dans `registry.ts`, rien d'autre ne bouge. La config d'import vit
  dans le module, **pas** dans la page Paramètres (qui ne porte que l'association et le login LDAP).
- Pas de commentaires qui répètent le nom : un commentaire = un *pourquoi* non évident.
- Logs : `log/slog` (jamais `fmt.Println`).
- Frontend : composants fonctionnels, client API typé (`web/src/api.ts`), auth + toasts via contexte ;
  gating par rôle dans `App.tsx` (AdminRoute) et `Layout.tsx`.

## Pièges connus

- `go:embed all:dist` exige que `web/dist` existe à la compilation. Un `web/dist/.gitkeep`
  est versionné pour que `go build` passe sur un clone neuf (UI vide tant que `make web`
  n'a pas tourné). Le build Docker reconstruit `dist` dans une étape Node dédiée.
- DB embarquée = **SQLite** (pur-Go, sans CGO). Externe via `IDM_DB_URL` (`postgres://` / `mysql://`).
- Le pattern nom/prénom utilise `\1`/`\2` ; en JSON les backslashes doivent être échappés
  (`"\\1{3}\\2{3}"`).
- SQLite est ouvert avec `busy_timeout` + `foreign_keys` ; garder ces pragmas pour l'accès concurrent.

## Hors-périmètre

- Pas d'auth pour l'instant (API ouverte).
