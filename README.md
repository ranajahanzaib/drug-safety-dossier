# PharmaLens

PharmaLens is an evidence workspace for retrospective pharmaceutical regulatory review. It retrieves public FDA and DailyMed records, pairs every finding with its upstream source link and SHA-256 snapshot hash, and keeps missing or unavailable source coverage explicit. It does not recommend treatment, substitution, or withdrawal.

![PharmaLens Overview](docs/screenshots/overview.png)

## Why PharmaLens

Pharmacovigilance, medical affairs, and regulatory operations teams routinely cross-reference fragmented public portals—openFDA (FAERS, Drug Labels, Enforcement, Shortages, Drugs@FDA) and DailyMed SPL—while trying to preserve an auditable trail of what each source returned at the time of review.

PharmaLens consolidates those live queries into a single dossier workspace with:

- **Configurable Ingredient Catalog:** 50 generic ingredient concepts with instant search (`GET /api/drugs`).
- **Multi-Source Safety Dossier:** Bounded, live Go API queries across openFDA labels, FAERS reaction counts, enforcement recalls, drug shortages, Drugs@FDA approvals, and DailyMed SPL records (`GET /api/dossier/{slug}`).
- **Content-Addressed Provenance:** Immutable local SHA-256 snapshots (`internal/storage`), per-source retrieval timestamps, configurable cache TTL (`SOURCE_CACHE_TTL`), and automatic last-good stale fallback when upstream portals fail.
- **Deterministic Label Version Comparison:** On-demand DailyMed SPL version history (`GET /api/labels/{setid}/history`) and section-level diffing (`GET /api/labels/{setid}/compare`) with whitespace normalization and JSON diff export.
- **Source Coverage & Freshness:** Live snapshot status tracking at `/api/sources/status` and in the Data quality view.
- **Browser-Persistent Watchlists & Export:** Local watchlist tracking and one-click JSON dossier export.

## Showcase

### Label Version Comparison

Compare historical DailyMed SPL revisions within the same SPL family, inspect section-level changes, export JSON diffs, and open the original content-addressed snapshots.

![PharmaLens Label Version Comparison](docs/screenshots/label-comparison.png)

### Data Quality & Snapshot Provenance

Track cache TTL, retrieval timestamps, HTTP status, and content-addressed SHA-256 snapshot hashes across all queried regulatory sources.

![PharmaLens Data Quality](docs/screenshots/data-quality.png)

## Quick Start

### Requirements

- **Go:** 1.24 or later
- **Node.js:** 22.12 or later
- **pnpm:** 12 (via Corepack)
- **Docker:** Optional (for containerized API + ingestion runs)

### Install & Run Locally

```sh
corepack pnpm install
```

Start the Go API and Vite development server in separate terminals (or run `make dev`):

```sh
make api
make web
```

Open [http://localhost:3002](http://localhost:3002). The Vite dev server proxies `/api` requests to `http://localhost:8080`.

### Container Setup

```sh
cp .env.example .env
docker compose up --build
```

The local API and web servers bind to loopback (`127.0.0.1`) by default, and the Docker Compose port mapping is also restricted to loopback.

## Configuration

| Variable           | Default                              | Description                                                               |
| :----------------- | :----------------------------------- | :------------------------------------------------------------------------ |
| `API_ADDR`         | `127.0.0.1:8080`                     | Bind address for the Go API server                                        |
| `CATALOG_PATH`     | `datasets/drug-catalog/catalog.json` | Path to the JSON ingredient catalog                                       |
| `SNAPSHOT_DIR`     | `./data/snapshots`                   | Directory for immutable SHA-256 source snapshots                          |
| `SOURCE_CACHE_TTL` | `15m`                                | Cache freshness duration before re-querying upstream                      |
| `OPENFDA_API_KEY`  | _(empty)_                            | Optional openFDA API key (server-side only; never expose in browser code) |

## Commands & Testing

```sh
make build          # Build API, ingestion CLI, and production web bundle
make test           # Run Go unit tests and frontend production build
make lint           # Check gofmt, go vet, and TypeScript types (tsc --noEmit)
make sync-initial   # Run bounded source retrieval for the ingredient catalog
make export-dossier DRUG=lisinopril  # Export a drug dossier JSON via API
```

Additional targeted sync targets: `make sync-labels`, `make sync-faers`, `make sync-recalls`, `make sync-shortages`, `make sync-approvals`.

## Architecture

- `apps/web/` — React 19, TypeScript, Vite, and TanStack Query frontend (`Overview`, `Drug dossiers`, `Label changes`, `Regulatory inbox`, `Watchlists`, `Data quality`).
- `services/api/` — Go HTTP server handling catalog queries, bounded upstream openFDA/DailyMed requests, snapshot caching, and SPL comparison endpoints.
- `services/ingestion/` — Bounded CLI worker for warming snapshots across the catalog.
- `internal/storage/` — Content-addressed SHA-256 snapshot store (`latest/` index + `objects/` immutable blobs).
- `internal/labels/` — Deterministic DailyMed SPL XML parser and section-level diff engine.
- `infrastructure/` — Containerfile (`docker/api.Dockerfile`) and Cloudflare Worker edge configuration.

Further documentation is available in [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md), [`docs/API.md`](docs/API.md), [`docs/DATA_SOURCES.md`](docs/DATA_SOURCES.md), [`docs/LABEL_DIFF_ENGINE.md`](docs/LABEL_DIFF_ENGINE.md), [`docs/LIMITATIONS.md`](docs/LIMITATIONS.md), and [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md).

## Data Semantics & Scope

FAERS report counts reflect matching submitted reports—not rates, incidence, causality, or comparative safety. Reports may have multiple versions and drug roles; the live query counts records matching the text product field. Label records represent submitted labeling and may differ from currently distributed or FDA-approved labeling. Recalls are shown only with their upstream record and must be matched to the exact product presentation. Empty results and source errors are distinct states.

The current release provides live retrieval and on-demand label comparison. It does not include multi-user authorization, a PostgreSQL-backed normalized store, scheduled synchronization, an automatic 30-day label-change feed or backfill, persistent review actions, or production deployment controls.

## License & Custom Work

[![Hire me](https://img.shields.io/badge/Open%20to%20work-work%40withrana.com-brightgreen)](mailto:work@withrana.com) [![LinkedIn](https://img.shields.io/badge/LinkedIn-workwithrana-0A66C2?style=flat&logo=linkedin&logoColor=white)](https://www.linkedin.com/in/workwithrana)
[![Upwork](https://img.shields.io/badge/Upwork-Hire%20Me-14A800?style=flat&logo=upwork&logoColor=white)](https://www.upwork.com/freelancers/~01bbcf6edb91a8df5f)
[![Contra](https://img.shields.io/badge/Contra-Hire%20Me-000000?style=flat)](https://contra.com/ranajahanzaib/)

**License:** MIT, see [LICENSE](LICENSE). Free for personal, academic, and commercial use.

**Author:** Rana Jahanzaib

**Need this built for your stack?** Email me what you're working on: work@withrana.com
