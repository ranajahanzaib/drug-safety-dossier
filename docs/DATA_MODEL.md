# Data model

The current app has one versioned JSON catalog entity (`name`, `category`) and source response envelopes (`source`, `url`, `retrievedAt`, `count`, `data`, `error`). Successful raw source payloads and retrieved SPL documents are persisted as immutable, content-addressed files; the latest-query index is local filesystem state. There is no normalized relational source store.

A future normalized model can separate ingredient concepts, aliases, product presentations, manufacturers, NDCs, applications, SPL sets and versions, FAERS cases and reactions, enforcement actions, shortage records, source snapshots, ingestion jobs, watchlists, review actions, and export artifacts. Cross-source relationships need a matching method and supporting source evidence; ambiguous identity matches should remain unresolved.
