# Limitations and data interpretation

- FAERS is a spontaneous report system. Reporting is voluntary for consumers and health professionals, incomplete, affected by publicity and reporting practices, and cannot establish that a drug caused an event. Counts are not incidence or risk estimates.
- The initial FAERS query uses a text product name match and a receipt-date window. It does not yet resolve report versions, deduplicate case versions, constrain suspect/concomitant roles, or establish product identity.
- Generic ingredient text is not a product identity. Strength, route, dosage form, release mechanism, combination ingredients, manufacturer, NDC, and application must be matched before operational conclusions.
- openFDA label records can differ from currently marketed or approved labeling. Approval status must be checked against Drugs@FDA for the exact application/product.
- Recall and shortage data are surfaced as source records. Ingredient matches alone cannot determine affected lots or product presentations.
- Upstream feeds can lag, change schemas, rate-limit clients, or be temporarily unavailable. An unavailable source is not a zero count.
- The current release caches raw upstream responses and historical SPL documents as immutable local filesystem snapshots and can serve the most recent stored payload when refresh fails. This local cache is not replicated or backed up automatically. Automatic DailyMed backfill, 30-day change feed, and persistent human review actions are not implemented. Values can change after the configured cache interval.
- Catalog entries are generic concepts only; aliases, product identifiers, salt relationships, and identity evidence are not curated yet.
- Watchlists are stored in browser local storage. They are not encrypted, synchronized, or backed up by the service.

Use the linked original record and applicable product labeling for human review. This software does not support autonomous clinical or supply decisions.
