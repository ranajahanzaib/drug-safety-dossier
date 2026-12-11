FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY services ./services
COPY datasets ./datasets
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./services/api && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /ingestion ./services/ingestion && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /healthcheck ./services/healthcheck
RUN mkdir -p /app/data/snapshots && chmod 0755 /app/data /app/data/snapshots
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /api /app/api
COPY --from=build /ingestion /app/ingestion
COPY --from=build /healthcheck /app/api-healthcheck
COPY --from=build /src/datasets /app/datasets
COPY --from=build --chown=65532:65532 /app/data/snapshots /app/data/snapshots
EXPOSE 8080
ENTRYPOINT ["/app/api"]
