<img src="https://cdn.slicesoft.dev/boat.svg" width="400" />

# ss-keel-gorm
Official GORM addon for Keel — SQL persistence with PostgreSQL, MySQL, MariaDB, SQLite, and SQL Server.

[![CI](https://github.com/slice-soft/ss-keel-gorm/actions/workflows/ci.yml/badge.svg)](https://github.com/slice-soft/ss-keel-gorm/actions)
[![Release](https://img.shields.io/github/v/release/slice-soft/ss-keel-gorm)](https://github.com/slice-soft/ss-keel-gorm/releases)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
[![Go Report Card](https://goreportcard.com/badge/github.com/slice-soft/ss-keel-gorm)](https://goreportcard.com/report/github.com/slice-soft/ss-keel-gorm)
[![Go Reference](https://pkg.go.dev/badge/github.com/slice-soft/ss-keel-gorm.svg)](https://pkg.go.dev/github.com/slice-soft/ss-keel-gorm)
![License](https://img.shields.io/badge/License-MIT-green)
![Made in Colombia](https://img.shields.io/badge/Made%20in-Colombia-FCD116?labelColor=003893)


## Database addon for Keel

`ss-keel-gorm` adds SQL database support to a [Keel](https://keel-go.dev) project via [GORM](https://gorm.io).
It is the official addon for relational databases in the Keel ecosystem.

Current stable release: `v1.7.0` (2026-04-22)  
Full documentation: [docs.keel-go.dev/en/addons/ss-keel-gorm](https://docs.keel-go.dev/en/addons/ss-keel-gorm/)

---

## 🚀 Installation

```bash
keel add gorm
```

The Keel CLI will:
1. Add `github.com/slice-soft/ss-keel-gorm` as a dependency.
2. Create `cmd/setup_gorm.go` and inject initialization code into `cmd/main.go`.
3. Add a `DATABASE_URL` environment variable example to both `.env` and `.env.example`.

---

## 🔭 Query tracing

Every GORM operation emits an OpenTelemetry client span — `SELECT items`,
`INSERT items`, ... — as a child of the request span when the query runs with
`db.WithContext(ctx)` (the generated repositories do). Spans carry
`db.system`, `db.collection.name`, `db.operation.name`, `db.query.text`
(placeholders only, never bound values) and `db.response.returned_rows`;
`gorm.ErrRecordNotFound` is not an error.

The spans go to the global tracer provider, so they appear as soon as
`ss-keel-otel` is enabled and cost nothing otherwise. Set
`database.disable-tracing=true` to turn them off.

---

## ⚙️ Configuration

### Via DSN (recommended)

```go
db, err := database.New(database.Config{
  Engine: database.EnginePostgres,
  DSN:    config.GetEnvOrDefault("DATABASE_URL", "postgres://user:pass@localhost:5432/db?sslmode=disable"),
  Logger: app.Logger(),
})
if err != nil {
  app.Logger().Error("failed to start app: %v", err)
}
defer db.Close()
```

### Via individual fields

```go
db, err := database.New(database.Config{
  Engine:   database.EnginePostgres,
  Host:     "localhost",
  Port:     5432,
  User:     "postgres",
  Password: "postgres",
  Database: "app",
})
```

---

## 🔑 Environment variables

| Variable | Example | Description |
|---|---|---|
| `DATABASE_ENGINE` | `sqlite` | Database engine. Options: `postgres`, `mysql`, `mariadb`, `sqlite`, `sqlserver`. Defaults to `sqlite` for local development. |
| `DATABASE_URL` | `./app.db` | Connection string or SQLite file path. Examples: `postgres://user:pass@host:5432/db?sslmode=disable`, `user:pass@tcp(host:3306)/db?parseTime=true` |

---

## 🗄️ Supported engines

| Engine | Constant |
|---|---|
| PostgreSQL | `database.EnginePostgres` |
| MySQL | `database.EngineMySQL` |
| MariaDB | `database.EngineMariaDB` |
| SQLite | `database.EngineSQLite` |
| SQL Server | `database.EngineSQLServer` |

---

## 🔗 Connection pool

Pool defaults applied when not overridden:

| Parameter | Default |
|---|---|
| `MaxOpenConns` | 25 |
| `MaxIdleConns` | 5 |
| `ConnMaxLifetime` | 30 min |
| `ConnMaxIdleTime` | 15 min |

Override via `Config.Pool`:

```go
db, err := database.New(database.Config{
  Engine: database.EnginePostgres,
  DSN:    config.GetEnvOrDefault("DATABASE_URL", "postgres://user:pass@localhost:5432/db?sslmode=disable"),
  Logger: app.Logger(),
  Pool: database.PoolConfig{
    MaxOpenConns:    50,
    MaxIdleConns:    10,
    ConnMaxLifetime: time.Hour,
    ConnMaxIdleTime: 20 * time.Minute,
  },
})
```

---

## 📦 Generic repository

`GormRepository[T, ID]` implements `core.Repository[T, ID]` and provides standard CRUD out of the box.

```go
type UserRepository = database.GormRepository[User, string]

func NewUserRepository(db *database.DBinstance) *UserRepository {
    return database.NewGormRepository[User, string](db)
}
```

Available methods: `FindByID`, `FindAll` (paginated), `Create`, `Update`, `Patch`, `Delete`.
- `FindPage(ctx, q, scopes...)` — a page of the rows the scopes select (filter, order), with the total. Without an `Order` scope pages are ordered by primary key.
Use `DB()` to access the underlying `*gorm.DB` for custom queries.

---

## 🧱 EntityBase

`ss-keel-gorm` ships a ready-made `EntityBase` struct you can embed in any GORM entity to get `ID`, `CreatedAt`, and `UpdatedAt` with the correct GORM tags pre-configured:

```go
type EntityBase struct {
    ID        string `json:"id"         gorm:"primaryKey"`
    CreatedAt int64  `json:"created_at" gorm:"autoCreateTime:milli"`
    UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime:milli"`
}
```

`CreatedAt` and `UpdatedAt` store Unix **milliseconds**. A `BeforeCreate` hook runs automatically before each insert and sets `ID` to a new UUID v4 if the field is empty — you do not need to generate IDs manually.

```go
type ProductEntity struct {
    database.EntityBase
    Name  string
    Price float64
}
```

---

## ❤️ Health checker

Register the database in the Keel health endpoint:

```go
app.RegisterHealthChecker(database.NewHealthChecker(db))
```

This exposes the database status under `GET /health`:

```json
{ "database": "UP" }
```

---

## 🔌 Custom engines (Oracle and others)

Use `RegisterDialector` to plug any third-party dialector:

```go
_ = database.RegisterDialector(database.EngineOracle, func(cfg database.Config) (gorm.Dialector, error) {
  // return oracleDriver.Open(cfg.DSN), nil
  return nil, errors.New("wire your Oracle dialector here")
})
```

---

## 🤚 CI/CD and releases

- **CI** runs on every pull request targeting `main` via `.github/workflows/ci.yml`.
- **Releases** are created automatically on merge to `main` via `.github/workflows/release.yml` using Release Please.

---

## 💡 Recommendations

* Use `DSN` for production deployments; it keeps the config flexible and avoids exposing individual credentials in code.
* Embed `GormRepository` or alias it in your domain layer to keep infrastructure details out of your business logic.
* Register `NewHealthChecker` so Keel's `/health` endpoint always reflects real database connectivity.

---

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for setup and repository-specific rules.
The base workflow, commit conventions, and community standards live in [ss-community](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md).

## Community

- 💬 **Questions and chat:** [SliceSoft Discord](https://discord.gg/JTTXyX5cEQ), channel `#help`
- 🐛 **Bugs, ideas and proposals:** [open an issue](https://github.com/slice-soft/ss-keel-gorm/issues/new/choose)
- 📜 **Governance:** the rules for every SliceSoft project live in [ss-community](https://github.com/slice-soft/ss-community). Key documents:

| Document | |
|---|---|
| [CONTRIBUTING.md](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md) | Workflow, commit conventions, and PR guidelines |
| [GOVERNANCE.md](https://github.com/slice-soft/ss-community/blob/main/GOVERNANCE.md) | Decision-making, roles, and release process |
| [CODE_OF_CONDUCT.md](https://github.com/slice-soft/ss-community/blob/main/CODE_OF_CONDUCT.md) | Community standards |
| [VERSIONING.md](https://github.com/slice-soft/ss-community/blob/main/VERSIONING.md) | SemVer policy and breaking changes |
| [SECURITY.md](https://github.com/slice-soft/ss-community/blob/main/SECURITY.md) | How to report vulnerabilities |
| [MAINTAINERS.md](https://github.com/slice-soft/ss-community/blob/main/MAINTAINERS.md) | Active maintainers |

## License

MIT License - see [LICENSE](LICENSE) for details.

## Links

- Website: [keel-go.dev](https://keel-go.dev)
- GitHub: [github.com/slice-soft/ss-keel-gorm](https://github.com/slice-soft/ss-keel-gorm)
- Documentation: [docs.keel-go.dev/en/addons/ss-keel-gorm](https://docs.keel-go.dev/en/addons/ss-keel-gorm/)

---

Made by [SliceSoft](https://slicesoft.dev) — Colombia 💙
