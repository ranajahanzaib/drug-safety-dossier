# Contributing

Contributions to PharmaLens are welcome. Open an issue for bugs or proposed
changes that affect data interpretation, source behavior, or the public API.
Small documentation corrections can be submitted directly as a pull request.

## Development setup

Requirements: Go 1.24 or later, Node.js 22.12 or later, and Corepack with pnpm 12. From the repository root:

```sh
corepack pnpm --dir apps/web install --frozen-lockfile
```

Run the API and web application in separate terminals with `make api` and
`make web`. The default local UI is at `http://localhost:3002`.

## Before opening a pull request

Run the checks relevant to the change:

```sh
gofmt -w internal services
go test ./...
go vet ./...
corepack pnpm --dir apps/web build
```

Include tests for behavioral changes. Document changes to source queries,
matching logic, count semantics, or evidence provenance. Never commit `.env`
files, API keys, credentials, local snapshots, or patient data. Describe user
visible effects and limitations in the pull request.
