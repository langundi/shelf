# Shelf

A CLI that generates starter folders for a Go backend.

## Install

```bash
go install github.com/langundi/shelf@latest
```

## Usage

Example:

```bash
shelf app -e -d
```

Output:

```
myapp/
├── bin/
├── cmd/
│   ├── api/main.go
│   └── migrate/
├── internal/
│   ├── db/
│   ├── handlers/
│   ├── middlewares/
│   └── services/
├── .env
└── docker-compose.yaml
```

## Flags

| Flag         | Short | Description                                   |
| ------------ | ----- | --------------------------------------------- |
| `--all`      | `-a`  | Enable all options below                      |
| `--init`     | `-i`  | Run `go mod init` (asks for your GitHub name) |
| `--env`      | `-e`  | Create an empty `.env`                        |
| `--docker`   | `-d`  | Create an empty `docker-compose.yaml`         |
| `--makefile` | `-m`  | Create an empty `Makefile`                    |
| `--version`  | `-v`  | Show version                                  |
| `--help`     | `-h`  | Show help                                     |
