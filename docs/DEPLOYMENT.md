# Deployment

The web app builds with `corepack pnpm --dir apps/web build`. The Go API is built from the repository root with `go build ./services/api`. `docker compose up --build` starts the API container.

The Wrangler configuration serves the built SPA and proxies `/api/*` to `API_ORIGIN`. Configure that variable for each Worker environment before development or deployment. The Worker does not synchronize source data; there is no authenticated sync route. Production use requires an authenticated API origin, durable storage, observability, and a reviewed synchronization workflow.

The planned architecture requires independently hosted Go API and ingestion services plus PostgreSQL. Object storage and request processing may incur provider charges. FDA and service credentials belong in server-side configuration and must not be exposed through frontend variables. The local API binds to `127.0.0.1:8080` and Vite serves the app on `127.0.0.1:3002`.
