# Evidence and provenance

Every returned source section carries its upstream dataset name, endpoint URL, retrieval time, and response payload or an error. The interface links to original FDA/DailyMed records when identifiers are present. An empty result is distinct from an upstream error.

Successful raw upstream response bodies are stored in local content-addressed snapshots. The SHA-256 of the exact payload is the snapshot ID, and `/api/sources/status` lists latest observations without returning raw payloads. The dossier response carries snapshot ID and checksum for each retrieved source. Snapshot objects are immutable; the local latest-query pointer can advance. R2 replication, a durable database registry, human-readable query manifests, stable finding-level evidence IDs, and signed exports are not implemented. JSON exports remain retrieval-time working documents, not complete archival evidence packs.
