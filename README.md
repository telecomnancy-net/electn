# ElectTN

Application de gestion d'élections : un backend Go qui expose une API décrite en
OpenAPI, et un frontend SvelteKit qui sert de BFF (le navigateur n'appelle que le
frontend).

## Structure

| Chemin | Rôle |
| --- | --- |
| `ElectTNBackend/` | Go 1.24, Echo, GORM, PostgreSQL. Contrat HTTP dans `internal/api/openapi.yml`. |
| `ElecTnFront/` | SvelteKit 2 / Svelte 5. Relaie `/api/*` vers le backend. |
| `docker-compose.yml` | Stack de production : PostgreSQL + backend + frontend. |
| `.env.example` | Variables attendues par la stack compose. |
| `.github/workflows/` | CI filtrée par chemins (`ElectTNBackend/**`, `ElecTnFront/**`). |

## Développement

Backend (Go 1.24.6+, PostgreSQL) :

```bash
cd ElectTNBackend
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
`ElecTnFront/.env.example` et `ElectTNBackend/.env.example`.

## Contrat API

`ElectTNBackend/internal/api/openapi.yml` est l'unique source de vérité :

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
docker build -t electtn-backend ElectTNBackend
docker build -t electtn-front ElecTnFront
```

## Tests

```bash
cd ElectTNBackend && go test ./cmd/... ./internal/... -count=1
cd ElecTnFront && pnpm check && pnpm lint && pnpm build
```
