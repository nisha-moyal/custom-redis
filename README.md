# Custom Redis

A small Redis-inspired TCP server written in Go. It supports basic `SET` and
`GET` commands, an in-memory LRU cache with TTLs, and append-only file
persistence.

## Features

- TCP server listening on port `6379`
- `SET key value` and `GET key` commands
- In-memory LRU cache with a capacity of 5 entries
- One-hour TTL for values set through the server
- Append-only persistence to `cache.aof`
- Replays persisted `SET` commands when the server starts

## Requirements

- Go 1.22.2 or later

## Run

From the project directory:

```sh
go run .
```

The server listens on `localhost:6379`. The AOF file, `cache.aof`, is created
in the current working directory if it does not already exist.

## Use

In another terminal, connect with a TCP client such as `nc`:

```sh
nc localhost 6379
```

Enter commands one per line. For example:

```text
SET greeting hello
OK
GET greeting
hello
GET missing
nil
```

Values may contain spaces.

## Persistence and expiration

Successful `SET` commands are appended to `cache.aof` and replayed when the
server starts. Replayed values receive a new one-hour TTL; the original
expiration time is not stored in the file.

Expired values are checked when retrieved. Periodic expiration cleanup is not
currently active.

## Project structure

```text
custom-redis/
├── go.mod
├── main.go
├── README.md
└── store/
    ├── cache.go
    └── persistence.go
```

Running the server creates `cache.aof` in the current working directory if it
does not already exist.