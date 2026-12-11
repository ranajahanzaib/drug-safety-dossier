# Security

The service has no user authentication, authorization, or workspace isolation. It does not persist personal data on the server. The watchlist is stored in the browser's local storage and is not synchronized. The service is suitable for local use or deployment behind an authenticated private network, not direct public exposure. The optional FDA key is read only by the server process. Source query values are URL-encoded, requests have timeouts and bounded response reads, and upstream source links are constructed without credentials.

Public deployment requires authentication and workspace authorization, CSRF protection and rate limiting where applicable, structured secret redaction, dependency scanning, request audit controls, secure headers, and operational monitoring. Requests should not contain clinical identifiers or patient data; the service does not need them.
