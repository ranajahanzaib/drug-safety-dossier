# Architecture

```mermaid
flowchart LR
 Browser[React + Vite] -->|same-origin /api| API[Go API]
 API --> FDA[openFDA endpoints]
 API --> DM[DailyMed v2]
 Catalog[Versioned ingredient catalog] --> API
 Worker[Cloudflare Worker: assets, proxy] --> API
 Worker --> R2[(R2 snapshot bucket: reserved)]
```

The current Go API is a bounded live-source adapter and catalog server. Independent upstream requests run concurrently, with finite HTTP timeouts and response size limits. Successful upstream responses are stored locally as immutable, content-addressed snapshots; a mutable latest pointer maps each sanitized query to its most recent observation. Fresh results are cached for a configurable interval, and a failed refresh can serve the last verified snapshot with an explicit stale state. The browser receives each source payload separately with retrieval time, source URL, snapshot checksum, and errors. The versioned catalog contains 50 generic concepts.

Planned but not yet implemented architecture: ingestion workers persist immutable raw responses to object storage and normalized identity/event/label records to PostgreSQL; analytical extracts are processed reproducibly with DuckDB; a scheduled edge trigger starts an external job. Historical label comparison must operate within the same SPL set ID and version family.
