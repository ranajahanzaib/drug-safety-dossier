# Label versions and comparison

`GET /api/labels/{SETID}/history` retrieves DailyMed's version history. `GET /api/labels/{SETID}/compare?from=N&to=M` compares two versions only within that same SPL set. Current XML is retrieved from DailyMed's SPL XML endpoint; older versions are retrieved from the documented versioned ZIP endpoint. Both original payloads are retained in the immutable local snapshot store and cited by SHA-256 content ID.

The deterministic parser matches sections by SPL section code, preserves the source title and text, collapses whitespace, and compares normalized text. Modified sections include a bounded word-level LCS diff (up to 1,500 tokens per section); larger sections are still identified with original before/after text and mark their word diff as truncated. Outputs are ordered by section code. The rule categorizes review priority by section name using the table in the plan; priority describes review order, not clinical severity.

Comparison is text-based: section content, including tables, is flattened into a single string. Results do not include cell-level table changes, paragraph alignment, an HTML diff view, or publication/effective-date analysis across version families. If a requested historical version is unavailable or XML cannot be parsed, the API returns an explicit error and does not fabricate a change.
