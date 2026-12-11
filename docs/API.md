# API

`GET /healthz` returns service status and configured catalog size.

`GET /api/drugs?q={text}` searches configured ingredient names and categories. It returns an array of `{name, category}`.

`GET /api/dossier/{slug}?period=5%20years` retrieves bounded records from supported sources. `period` accepts `12 months`, `3 years`, or defaults to `5 years`. Each source object contains its source name, source endpoint URL, retrieval timestamp, result count (where available), result payload, or an explicit error.

`GET /api/labels/{setid}/history` returns the DailyMed history for an SPL family. `GET /api/labels/{setid}/compare?from={version}&to={version}` compares two versions in that same family and returns changed sections, bounded word differences, review-priority categories, and immutable source snapshot IDs. `GET /api/snapshots/{sha256}` retrieves the exact retained payload for a cited snapshot ID.

Source errors are per-source; a partial dossier remains available. Source URLs do not contain the optional `OPENFDA_API_KEY`. The API currently has no authentication and is intended for local/private deployment only.
