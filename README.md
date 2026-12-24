# Go ClickHouse Ping Monitor

A simple personal learning project that checks whether the local ClickHouse HTTP ping endpoint is responding.

## What I am practicing

- Go variables, functions and if/else
- Basic HTTP requests
- Connection failures and status codes
- Go unit tests
- Running a database in Docker for a local lab

## Run locally

Requires Go 1.22+ and Docker Compose. Set a throwaway local database password before starting the disposable database.

```bash
read -rsp 'Local ClickHouse password: ' CLICKHOUSE_PASSWORD; echo
export CLICKHOUSE_PASSWORD
docker compose up -d
# Wait for ClickHouse to start.
go run .
go test ./...
```

Expected output:

```text
ClickHouse HTTP endpoint is online
```

To see how the program handles a failure:

```bash
docker compose stop clickhouse
go run .
```

After the lab, remove the disposable database and its volume:

```bash
docker compose down -v
unset CLICKHOUSE_PASSWORD
```

## How it works

The program sends a GET request to the local ClickHouse `/ping` endpoint. It checks for HTTP 200, prints the result and exits with a failure code if the connection or response is unsuccessful.

This is a beginner-level connectivity check, not a database query, cluster health monitor, or production implementation. The GitHub Actions workflow runs the simple Go test and go vet. The Compose lab has not been run in the creation environment.

The local database is bound to loopback. Keep passwords out of source code and review supported image versions before real-world use.
