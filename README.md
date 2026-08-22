# Signal Archive

Signal Archive is a small Go HTTP service for preserving field observation records for a research team. It supports ingestion, filtered search, review state transitions, and JSONL archive export.

## Run

```bash
go run ./cmd/archive-server
```

The service listens on `127.0.0.1:18081`.

## Test

```bash
go build ./...
go test ./...
```

## API examples

```bash
curl -X POST http://127.0.0.1:18081/v1/records -H 'content-type: application/json' \
  -d '{"title":"Aurora trace","summary":"short trace","source":"station-a","place":"ridge-7","observed_at":"2026-01-02T03:04:05Z","tags":["night","clear"]}'
curl 'http://127.0.0.1:18081/v1/records?source=station-a'
curl -X POST http://127.0.0.1:18081/v1/records/<id>/review -H 'content-type: application/json' \
  -d '{"decision":"approve","reviewer":"reviewer-1","note":"looks good"}'
curl 'http://127.0.0.1:18081/v1/archive/export?state=approved'
```
