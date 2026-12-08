# ElectTN

Application de gestion d'élections : un backend Go qui expose une API décrite en
OpenAPI, et un frontend SvelteKit qui sert de BFF (le navigateur n'appelle que le
frontend).

## Structure

| Chemin | Rôle |
| --- | --- |
| `ElecTnBackend/` | Go 1.24, Echo, GORM, PostgreSQL. Contrat HTTP dans `internal/api/openapi.yml`. |
| `ElecTnFront/` | SvelteKit 2 / Svelte 5. Relaie `/api/*` vers le backend. |
| `docker-compose.yml` | Stack de production : PostgreSQL + backend + frontend. |
| `.env.example` | Variables attendues par la stack compose. |
| `.github/workflows/` | CI filtrée par chemins (`ElecTnBackend/**`, `ElecTnFront/**`) et CD des images sur release. |

## Développement

Backend (Go 1.24.6+, PostgreSQL) :

```bash
cd ElecTnBackend
./scripts/db.sh start
go run ./cmd/server
```

Frontend (Node 24, pnpm) :

```bash
cd ElecTnFront
pnpm install
pnpm dev
```

Le frontend lit `API_INTERNAL_URL` (défaut `http://localhost:8080`). Voir
`ElecTnFront/.env.example` et `ElecTnBackend/.env.example`.

## Annonces par email

Un administrateur peut, depuis `Administration → Communication`, sélectionner
des élections puis envoyer un email à tous les comptes. Chaque destinataire ne
reçoit que les élections où il peut réellement candidater ou voter ; les
utilisateurs sans élection éligible ne reçoivent rien. L'envoi est asynchrone et
son avancement (envoyés, échecs, relance des échecs) reste visible dans la page.

En développement, laisser `SMTP_HOST` vide : les emails sont écrits dans les
logs du backend, ce qui permet de tester toute l'interface sans serveur SMTP.
Pour un envoi réel, renseigner `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM` et, si
nécessaire, `SMTP_USERNAME`/`SMTP_PASSWORD`. `SMTP_ENCRYPTION` vaut `starttls`
par défaut (`tls` pour le port 465), et `MAIL_TIMEZONE` règle le fuseau des dates
affichées dans les emails (`Africa/Tunis` par défaut). En mode production, le
backend refuse de démarrer sans serveur SMTP et connexion chiffrée.

## Contrat API

`ElecTnBackend/internal/api/openapi.yml` est l'unique source de vérité :

- `go generate ./...` produit `internal/api/generated.go` (oapi-codegen) ;
- `pnpm generate:api` produit `ElecTnFront/src/lib/api/schema.d.ts` (openapi-typescript).

La CI frontend régénère le schéma et échoue si le fichier commité est différent.

## Docker

```bash
cp .env.example .env   # renseigner les secrets (voir les commentaires)
docker compose up -d --build
```

Seul le frontend publie un port (`FRONT_PORT`, défaut `3000`) ; le backend et
PostgreSQL restent sur le réseau interne. `PUBLIC_URL` doit être en HTTPS, et
`APP_URL`, `ALLOWED_ORIGINS`, `GOOGLE_REDIRECT_URL` et `ORIGIN` en sont dérivés.

Images séparées :

```bash
docker build -t electtn-backend ElecTnBackend
docker build -t electtn-front ElecTnFront
```

## CD / Images publiées

Publier une GitHub Release déclenche `.github/workflows/release.yml`. Les tests
backend et frontend tournent d'abord, puis les deux images sont poussées sur
GitHub Container Registry avec le tag de la release (par exemple `v1.2.3`) :

- `ghcr.io/remif1908/electn/backend:<tag>`
- `ghcr.io/remif1908/electn/frontend:<tag>`

Une release stable pousse aussi `:latest` ; une pre-release ne pousse que son
tag.

```bash
docker pull ghcr.io/remif1908/electn/backend:v1.2.3
docker pull ghcr.io/remif1908/electn/frontend:v1.2.3
```

Les packages GHCR sont privés par défaut. Après la première release, rendre
chaque package public une seule fois (Package settings → Danger Zone → Change
visibility → Public) : les versions suivantes restent publiques. Cette étape ne
peut pas être automatisée avec `GITHUB_TOKEN`, l'API des packages exigeant un
PAT classique.

## Tests

```bash
cd ElecTnBackend && go test ./cmd/... ./internal/... -count=1
cd ElecTnFront && pnpm check && pnpm lint && pnpm build
```
