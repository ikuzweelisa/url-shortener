# URL Shortener

A simple and Tiny URL Generator.

## Prerequisites

- Docker
- [Goose](https://github.com/pressly/goose) - Database migration tool
- [SQLC](https://sqlc.dev/) - SQL Compiler

## Setup

### Envirnoment Variables

```bash
cp .env.example .env
```

### Start Databases

```bash
docker compose up -d
```

### Run Migrations

```bash
goose up
```

## Development

Build the application:

```bash
make build
```

Run with live reload:

```bash
make run
```

Clean build artifacts:

```bash
make clean
```
