# Operations

- Check `GET /healthz` for process health and catalog size.
- Follow structured Go logs for request path and elapsed time; do not log upstream keys.
- The upstream adapter makes at most six concurrent requests per dossier view, has 27-second request contexts, and reads at most 5 MiB per response.
- FDA access limits are enforced by openFDA and may vary with key usage. For high-frequency use, configure a server-side key and add request caching/rate controls.
- An upstream failure is returned at the relevant source panel; retrying reissues the live queries.
- Raw source responses are retained under `SNAPSHOT_DIR` (default `./data/snapshots`) in immutable, SHA-256-addressed objects. Keep this directory on durable storage and include it in local backups. Configure `SOURCE_CACHE_TTL` (default `15m`) to control fresh-cache reuse.
- The source snapshots are local filesystem storage. There is no durable database job queue, scheduled sync, automated retention, or database backup procedure in this release.
