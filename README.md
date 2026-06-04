# id-manager

Générateur et gestionnaire d'identifiants : API REST + UI React, le tout dans
**un seul binaire / un seul conteneur**. Merci Claude.

- **Backend** : Go (`net/http` routeur stdlib), GORM
- **Frontend** : React + TypeScript (Vite), compilé et **embarqué** dans le binaire (`go:embed`)
- **Base de données** : SQLite embarqué par défaut (pur-Go, sans CGO), ou PostgreSQL / MySQL externe — choisi au runtime
- **Auth** : comptes en base (email + mot de passe bcrypt), rôles `admin` / `operator` / `reader`, session par cookie signé pour l'UI **et** tokens API (Bearer) pour les scripts

## Fonctionnalités

- **Génération nom/prénom** : pattern type `\1{3}\2{3}` (3 lettres du prénom + 3 du nom).
  Parcours déterministe de toutes les combinaisons de lettres en ordre, en évitant les collisions.
  Normalisation des noms (accents, traits d'union, particules : `du jardin` → `jardin`).
- **Génération aléatoire** : à partir d'une regex (`[a-z]{3}[0-9]{3}` → `kqf729`).
- **Ajout manuel** : réserve une valeur existante (type `MANUAL`).
- **Liste / suppression** des identifiants.
- **Exclusions (blocklist)** : regex interdites, appliquées à la génération et à l'ajout
  (recherche insensible à la casse : `sex` bloque `sex666`, `^sex666$` bloque la valeur exacte).
- **Association utilisateur** (optionnelle, activable dans les Paramètres) : lie un identifiant à un
  nom/prénom. Désactivée, la liaison se gère ailleurs (un AD est l'endroit idéal — centralisé et sécurisé).
- **Import** : page modulaire (un module par source, extensible). Module **Active Directory** :
  peuple la base depuis un AD/LDAP — connexion et mapping saisis dans le module, **testés/prévisualisés
  puis importés sans rien enregistrer** (usage occasionnel) ; l'attribut servant de valeur est
  paramétrable (ex. `sAMAccountName`), avec `givenName`/`sn` vers l'association.
- **Comptes & rôles** : `admin` / `operator` / `reader`. Gestion (création, édition, suppression)
  des utilisateurs et des tokens API depuis l'UI.

## Démarrage rapide

### Docker (tout-en-un, SQLite embarqué)

```bash
docker compose up --build
# UI + API : http://localhost:7070
```

### Avec PostgreSQL externe

```bash
docker compose -f docker-compose.yml -f docker-compose.postgres.yml up --build
```

### Local

```bash
make build      # build l'UI React puis le binaire Go (UI embarquée)
make run        # lance sur :7070 (SQLite sous ./data)
```

Développement avec hot-reload (deux terminaux) :

```bash
go run ./cmd/id-manager        # API sur :7070
cd web && npm run dev          # UI sur :5173, proxy /api → :7070
```

## Configuration (variables d'environnement)

| Variable          | Défaut                | Description                                                        |
| ----------------- | --------------------- | ----------------------------------------------------------------- |
| `IDM_PORT`             | `7070`            | Port d'écoute HTTP                                                 |
| `IDM_DB_URL`           | _(vide → SQLite)_ | `postgres://host:port/db`, `mysql://host:port/db`, ou `sqlite:chemin` |
| `IDM_DB_USER`          | —                 | Utilisateur DB (injecté si absent de l'URL)                       |
| `IDM_DB_PASSWORD`      | —                 | Mot de passe DB                                                   |
| `IDM_DB_DDL`           | `update`          | `none` / `validate` désactivent l'auto-migration du schéma        |
| `IDM_ADMIN_EMAIL`      | `admin@local`     | Email de l'admin initial (créé uniquement si la base n'a aucun compte) |
| `IDM_ADMIN_PASSWORD`   | _(généré)_        | Mot de passe de l'admin initial ; si absent, un mot de passe est généré et **loggé au démarrage** |
| `IDM_SESSION_SECRET`   | _(éphémère)_      | Clé HMAC des cookies de session ; sans elle, clé aléatoire (sessions perdues au redémarrage) |
| `IDM_COOKIE_SECURE`    | `false`           | `true` derrière HTTPS (cookies `Secure`)                          |

Ces paramètres se configurent **dans l'UI** (association et login LDAP sur la page *Paramètres* ;
la connexion d'import AD sur la page *Import*, module par module) ou se seedent via env / fichier
JSON (`IDM_CONFIG_FILE`). Les mots de passe de bind sont **chiffrés au repos** (AES-256-GCM,
clé `IDM_SECRET_KEY` ou dérivée de `IDM_SESSION_SECRET`) :

- Association / import AD : `IDM_ASSOCIATION_ENABLED`, `IDM_AD_URL`, `IDM_AD_BIND_DN`,
  `IDM_AD_BIND_PASSWORD`, `IDM_AD_BASE_DN`, `IDM_AD_FILTER`, `IDM_AD_ATTRIBUTE`,
  `IDM_AD_FIRSTNAME_ATTR`, `IDM_AD_LASTNAME_ATTR`.
- Login LDAP : `IDM_LDAP_LOGIN_ENABLED`, `IDM_LDAP_URL`, `IDM_LDAP_STARTTLS`, `IDM_LDAP_BIND_DN`,
  `IDM_LDAP_BIND_PASSWORD`, `IDM_LDAP_BASE_DN`, `IDM_LDAP_USER_ATTR`, `IDM_LDAP_ADMIN_GROUP`,
  `IDM_LDAP_OPERATOR_GROUP`, `IDM_LDAP_READER_GROUP`.

## Debug / dépannage

Active les logs détaillés (sortie standard du conteneur) :

```bash
IDM_LOG_LEVEL=debug   # ou IDM_DEBUG=true ; valeurs : debug|info|warn|error
```

En `debug`, l'échange LDAP/AD est tracé étape par étape (jamais les mots de passe) :
dial, StartTLS, bind du compte de service, **filtre de recherche** et **base DN**, **nombre d'entrées**
trouvées, **`memberOf`** de l'utilisateur, et le **groupe qui a (ou non) matché**. Le login LDAP
échouant **bascule sur l'auth locale** : sans debug, la cause réelle (bind, base DN, attribut, groupe)
est masquée par un simple « invalid email or password » — le log debug la révèle. Le bouton
*Tester la connexion* (Paramètres / module Import) renvoie aussi le message d'erreur réel.

## Authentification & rôles

- **UI** : login email + mot de passe → cookie de session signé (HttpOnly).
- **Scripts** : token API en en-tête `Authorization: Bearer <token>` (créé par un admin dans l'UI,
  affiché une seule fois). Chaque token porte un rôle.
- **Rôles** (ordonnés `reader < operator < admin`) :
  - `reader` — lecture seule (`GET` identifiants & exclusions) ;
  - `operator` — reader + **génère/enregistre des identifiants** (UI et API) ;
  - `admin` — tout (exclusions, utilisateurs, tokens, paramètres, imports).
  Les comptes s'éditent dans l'UI (rôle + mot de passe ; le dernier admin ne peut être rétrogradé).
- **Login LDAP** (optionnel, page Paramètres) : authentifie les humains contre un annuaire
  (LDAP, LDAPS, ou LDAP + **STARTTLS**).
  **Pas de synchronisation** — le compte local est créé à la première connexion réussie, avec le
  rôle déduit de l'appartenance au **groupe admin, operator ou reader** configuré (DN ou CN ;
  admin prioritaire). Hors de ces groupes → refus. Les comptes locaux (admin initial) restent utilisables :
  le LDAP est tenté d'abord, avec repli sur l'authentification locale.

```bash
# Script avec un token reader
curl -H "Authorization: Bearer idm_xxx" localhost:7070/api/identifiers
```

## API REST

| Méthode  | Route                          | Description                                  |
| -------- | ------------------------------ | -------------------------------------------- |
| `POST`   | `/api/identifiers/generate`    | Génère un identifiant (NAME_BASED / RANDOM_PATTERN) |
| `POST`   | `/api/identifiers`             | Ajoute une valeur manuelle                   |
| `GET`    | `/api/identifiers`             | Liste les identifiants                       |
| `GET`    | `/api/identifiers/{id}`        | Récupère un identifiant                      |
| `DELETE` | `/api/identifiers/{id}`        | Supprime un identifiant                      |
| `GET`    | `/api/blocklist`               | Liste les exclusions (reader+)               |
| `POST`   | `/api/blocklist`               | Ajoute une regex d'exclusion                 |
| `DELETE` | `/api/blocklist/{id}`          | Supprime une exclusion                       |
| `POST`   | `/api/auth/login`              | Connexion (email + mot de passe) → cookie    |
| `POST`   | `/api/auth/logout`             | Déconnexion                                  |
| `GET`    | `/api/auth/me`                 | Identité courante + rôle                     |
| `GET/POST/PUT/DELETE` | `/api/users[/{id}]` | Gestion des comptes : liste, création, édition (rôle/mot de passe), suppression (admin) |
| `GET/POST/DELETE` | `/api/tokens[/{id}]`  | Gestion des tokens API (admin)               |
| `GET/PUT` | `/api/settings`               | Paramètres (admin)                           |
| `POST`   | `/api/ad/test`                 | Teste la connexion AD + aperçu — config dans le corps (admin) |
| `POST`   | `/api/ad/import`               | Importe les entrées AD — config dans le corps (admin) |
| `POST`   | `/api/ldap/test`               | Teste la connexion de login LDAP — config dans le corps (admin) |
| `GET`    | `/api/health`                  | Healthcheck (public)                         |

Lectures (`GET` identifiants/exclusions) : `reader`+. Génération/enregistrement d'identifiants :
`operator`+. Suppression, exclusions et administration : `admin`.

Exemples :

```bash
curl -X POST localhost:7070/api/identifiers/generate \
  -H 'Content-Type: application/json' \
  -d '{"type":"NAME_BASED","firstName":"Jean","lastName":"Dupont","pattern":"\\1{3}\\2{3}"}'
# → {"id":1,"value":"jeadup","type":"NAME_BASED",...}

curl -X POST localhost:7070/api/identifiers/generate \
  -H 'Content-Type: application/json' \
  -d '{"type":"RANDOM_PATTERN","pattern":"[a-z]{3}[0-9]{3}"}'
```

Codes d'erreur : `400` (requête invalide), `404` (introuvable), `409` (doublon / espace épuisé),
`422` (valeur bloquée). Corps : `{"error": "...", "message": "..."}`.

## Structure

```
cmd/id-manager/      # point d'entrée, câblage, seed admin, arrêt gracieux
internal/
  domain/            # entités et value types (Identifier, BlockedPattern, User, APIToken, Setting)
  generation/        # combinaisons, normalisation, name-pattern, regex, générateur
  storage/           # config DB (sqlite/pg/mysql), ouverture GORM, repos
  service/           # logique métier (identifiants, blocklist, users, tokens)
  settings/          # paramètres en base, accesseurs typés, seed env/fichier
  auth/              # bcrypt, génération de tokens, cookies de session signés
  ad/                # lecture Active Directory / LDAP
  api/               # routeur net/http, middleware d'auth, handlers, DTOs
  apperr/            # erreurs typées → codes HTTP
web/                 # SPA React (Vite), embarquée via go:embed (web/dist)
```

## Tests

```bash
make test   # go test ./...
```

Couvre la normalisation des noms, le parsing des patterns, le générateur (déterminisme + collisions),
la résolution de config DB, et l'intégration service/repo sur SQLite en mémoire.

## Licence

Distribué sous licence **Apache 2.0** — voir [LICENSE](LICENSE) et [NOTICE](NOTICE).
