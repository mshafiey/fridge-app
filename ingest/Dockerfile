# Build from the repo root: docker build -f ingest/Dockerfile .
FROM golang:1.23-alpine AS build
WORKDIR /src/ingest
COPY ingest/go.mod ingest/go.sum ./
RUN go mod download
COPY ingest/*.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /ingest .

# Contract tests read ../contracts.
FROM build AS test
COPY contracts /src/contracts
ENTRYPOINT ["sh", "-c", "test -z \"$(gofmt -l .)\" && go vet ./... && go test ./..."]

FROM gcr.io/distroless/static-debian12:nonroot AS app
COPY --from=build /ingest /ingest
EXPOSE 8080
ENTRYPOINT ["/ingest"]
