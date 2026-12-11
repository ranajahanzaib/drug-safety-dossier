.PHONY: setup dev api web build test lint sync-initial sync-labels sync-faers sync-recalls sync-shortages sync-approvals export-dossier

API_ORIGIN ?= http://localhost:8080
DRUG ?= lisinopril
SYNC_LIMIT ?= 0
SYNC_CONCURRENCY ?= 2

setup:
	go mod download
	corepack pnpm install

dev:
	@set -eu; go run ./services/api & api_pid=$$!; corepack pnpm --dir apps/web dev & web_pid=$$!; trap 'kill $$api_pid $$web_pid 2>/dev/null || true' INT TERM EXIT; wait $$api_pid $$web_pid

api:
	go run ./services/api

web:
	corepack pnpm --dir apps/web dev

build:
	go build -o /tmp/pharmalens-api ./services/api
	go build -o /tmp/pharmalens-ingestion ./services/ingestion
	corepack pnpm --dir apps/web build

test:
	go test ./...
	corepack pnpm --dir apps/web build

lint:
	test -z "$$(gofmt -l internal services)"
	go vet ./...
	corepack pnpm --dir apps/web exec tsc --noEmit

sync-initial:
	go run ./services/ingestion -api=$(API_ORIGIN) -limit=$(SYNC_LIMIT) -concurrency=$(SYNC_CONCURRENCY)

sync-labels:
	go run ./services/ingestion -api=$(API_ORIGIN) -limit=$(SYNC_LIMIT) -concurrency=$(SYNC_CONCURRENCY) -sources=labels,dailymed

sync-faers:
	go run ./services/ingestion -api=$(API_ORIGIN) -limit=$(SYNC_LIMIT) -concurrency=$(SYNC_CONCURRENCY) -sources=faers

sync-recalls:
	go run ./services/ingestion -api=$(API_ORIGIN) -limit=$(SYNC_LIMIT) -concurrency=$(SYNC_CONCURRENCY) -sources=recalls

sync-shortages:
	go run ./services/ingestion -api=$(API_ORIGIN) -limit=$(SYNC_LIMIT) -concurrency=$(SYNC_CONCURRENCY) -sources=shortages

sync-approvals:
	go run ./services/ingestion -api=$(API_ORIGIN) -limit=$(SYNC_LIMIT) -concurrency=$(SYNC_CONCURRENCY) -sources=approvals

export-dossier:
	curl --fail --silent --show-error '$(API_ORIGIN)/api/dossier/$(DRUG)' > '$(DRUG)-evidence.json'

