# API Contract

Primary API:

- `POST /api/v1/links` creates a short link or returns the existing mapping for the same `original_url`
- `GET /api/v1/links/{short_code}` returns link metadata in JSON
- `GET /{short_code}` performs a browser-friendly redirect
- `GET /healthz` is a liveness check
- `GET /ready` is a readiness check
- `GET /admin/log-level` and `POST /admin/log-level?level=...` provide runtime log-level control

Core contract decisions:

- `short_code` is always exactly 10 characters long
- allowed characters are `A-Z`, `a-z`, `0-9`, `_`
- the service is idempotent for the same `original_url`
- `POST /api/v1/links` returns `201` for a new mapping and `200` when the mapping already exists
- redirects use `302 Found`

OpenAPI structure:

- `docs/openapi.yaml` is the only main entry point
- `docs/openapi/paths/` contains endpoint definitions split by path
- `docs/openapi/components/parameters/` contains reusable parameters
- `docs/openapi/components/schemas/` contains reusable request and response schemas

Request example:

```json
{
  "original_url": "https://example.com/products/42?ref=campaign"
}
```

Successful creation response:

```json
{
  "short_code": "AbC123xyZ_",
  "short_url": "http://localhost:8080/AbC123xyZ_",
  "original_url": "https://example.com/products/42?ref=campaign",
  "reused": false
}
```

Existing mapping response:

```json
{
  "short_code": "AbC123xyZ_",
  "short_url": "http://localhost:8080/AbC123xyZ_",
  "original_url": "https://example.com/products/42?ref=campaign",
  "reused": true
}
```

Error response format:

```json
{
  "error": {
    "code": "invalid_argument",
    "message": "original_url must be a valid absolute URL"
  }
}
```
