# Go: Zero to Hero Exercises

A progressive set of 20 exercises to learn Go from scratch to backend-ready.

## How to use

Each exercise has:
- **`main.go`** — starter code with TODOs for you to complete
- **`solution.go`** — reference solution (don't peek too early!)

Run an exercise:
```bash
cd exercises/01-hello-world
go run main.go
```

Run tests (where available):
```bash
go test ./...
```

## Exercise Map

### Level 1: Foundations (01-06)
| # | Topic | Key Concepts |
|---|-------|-------------|
| 01 | Hello World | packages, imports, main, fmt |
| 02 | Variables & Types | var, :=, int, float64, string, bool, constants |
| 03 | Control Flow | if/else, for, switch, range |
| 04 | Functions | params, returns, multiple returns, variadic, closures |
| 05 | Arrays & Slices | fixed arrays, slices, append, copy, slice tricks |
| 06 | Maps | create, read, update, delete, check existence |

### Level 2: Core Go (07-10)
| # | Topic | Key Concepts |
|---|-------|-------------|
| 07 | Structs | fields, embedding, constructors |
| 08 | Pointers | &, *, dereferencing, nil |
| 09 | Methods & Interfaces | receiver methods, interfaces, type assertions |
| 10 | Error Handling | error type, custom errors, wrapping, sentinel errors |

### Level 3: Concurrency (11-13)
| # | Topic | Key Concepts |
|---|-------|-------------|
| 11 | Goroutines | go keyword, sync.WaitGroup, sync.Mutex |
| 12 | Channels | buffered/unbuffered, directional, select |
| 13 | Concurrency Patterns | worker pools, fan-in/fan-out, context |

### Level 4: Real-World Go (14-22)
| # | Topic | Key Concepts |
|---|-------|-------------|
| 14 | Packages & Modules | go mod, exports, internal packages |
| 15 | Testing | unit tests, table-driven tests, benchmarks |
| 16 | Generics | type params, constraints, generic data structures |
| 17 | JSON & HTTP | encoding/json, net/http, API client |
| 18 | Database | database/sql, CRUD, migrations |
| 19 | CLI Tool | flags, args, cobra-style subcommands |
| 20 | REST API | router, middleware, handlers, full CRUD API |
| 21 | PostgreSQL | pgx, connection pooling, parameterized queries, transactions |
| 22 | Kafka | producer, consumer, consumer groups, graceful shutdown |

## Docker Services

Exercises 21-22 require external services. Start them with:

```bash
docker compose up -d
```

This starts:
- **PostgreSQL** on `localhost:5432` (user: `postgres`, password: `postgres`, db: `goexercises`)
- **Kafka** on `localhost:9092` (KRaft mode, no Zookeeper)

Stop them with:
```bash
docker compose down
```
