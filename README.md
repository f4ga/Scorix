
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=12&height=200&section=header&text=🪨%20SLA&fontSize=70&fontAlignY=40&animation=fadeIn" alt="Header">
  <img src="https://capsule-render.vercel.app/api?type=rect&color=gradient&customColorList=1&height=60&section=header&text=🔥%20Scoria%20Log%20Analyzer%20|%20High‑performance%20log%20tool%20powered%20by%20ScoriaDB&fontSize=20&fontAlignY=50&animation=twinkling" alt="Subtitle">
  <br><br>

  [![CI](https://github.com/f4ga/sla/actions/workflows/ci.yml/badge.svg)](https://github.com/f4ga/sla/actions/workflows/ci.yml)
  [![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://go.dev/)
  [![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)

  <br>
  <table align="center" style="font-size: 1.4em; line-height: 2;">
    <tr><td>📖</td><td><a href="#-what-is-sla">What is SLA</a></td></tr>
    <tr><td>✨</td><td><a href="#-features">Features</a></td></tr>
    <tr><td>🚀</td><td><a href="#-quick-start">Quick start</a></td></tr>
    <tr><td>🛠️</td><td><a href="#%EF%B8%8F-commands">Commands</a></td></tr>
    <tr><td>📄</td><td><a href="#-license">License</a></td></tr>
  </table>
</div>

---

## 📖 What is SLA?

**SLA (Scoria Log Analyzer)** is a command-line tool that imports, searches, and analyzes logs using [ScoriaDB](https://github.com/f4ga/ScoriaDB) as its embedded storage engine. It brings database‑backed log analysis without external dependencies – just a single binary.

- **Import** JSON and plain‑text logs with batch inserts for high throughput.
- **Query** logs by time range, severity, message content, and arbitrary JSON fields.
- **Aggregate** data with count, sum, avg, percentiles (P50, P95, P99) and group by any field.
- **Live tail** new records in real time.
- **Serve** via gRPC for remote access.

---

## ✨ Features

| Feature | Description |
| :--- | :--- |
| **Blazing‑fast import** | WriteBatch API inserts thousands of records per second. |
| **Database‑backed search** | Uses ScoriaDB's prefix `Scan` for indexed time‑range queries. |
| **Rich filtering** | Filter by `level`, `message` content, or arbitrary JSON fields (`where`). |
| **Powerful aggregation** | Group by any field and compute `count`, `sum`, `avg`, `min`, `max`, percentiles. |
| **Live tail** | Follow new log entries as they are imported (`--follow`). |
| **Server mode** | Expose gRPC (and HTTP health) endpoints for remote access. |

---

## 🚀 Quick start

```bash
# clone and build
git clone https://github.com/f4ga/sla.git
cd sla
go build -o sla ./cmd/sla

# import JSON logs
./sla import app.log

# search errors from the last hour
./sla query --level ERROR

# aggregate: top‑5 endpoints by P95 latency
./sla stats --field endpoint --function p95 --value-field latency --limit 5

# live tail
./sla query --follow

# server mode
./sla serve --http :8080
```

---

## 🛠️ Commands

### `import` – load logs into the database

```
sla import [flags] [file]
```

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--format`, `-f` | string | `json` | Input format: `json` or `text` |
| `--batch`, `-b` | int | `5000` | WriteBatch size for faster insert |
| `--db`, `-d` | string | `./data` | Path to the ScoriaDB data directory |

### `query` – search logs with filters

```
sla query [flags]
```

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--from`, `-f` | string | `-1h` | Start of time range (RFC3339 or relative like `-1h`) |
| `--to`, `-t` | string | `now` | End of time range |
| `--level`, `-l` | string | (all) | Filter by level: `ERROR`, `WARN`, `INFO`, `DEBUG` |
| `--message`, `-m` | string | (all) | Substring in the message field |
| `--where`, `-w` | string | (all) | Arbitrary JSON field filter (`status>=500`, `method=POST`) |
| `--limit`, `-n` | int | `100` | Maximum number of results |
| `--output`, `-o` | string | `table` | Output format: `table`, `json`, `jsonl` |
| `--follow`, `-F` | bool | `false` | Keep watching for new records (live tail) |
| `--db`, `-d` | string | `./data` | Path to the ScoriaDB data directory |

### `stats` – aggregate and summarize

```
sla stats [flags]
```

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--from`, `-f` | string | `-1h` | Start of time range |
| `--to`, `-t` | string | `now` | End of time range |
| `--field`, `-d` | string | `level` | Field to group by |
| `--function`, `-u` | string | `count` | Aggregation: `count`, `sum`, `avg`, `min`, `max`, `p50`, `p95`, `p99` |
| `--value-field`, `-v` | string | (none) | Numeric field for aggregation (e.g., `latency`) |
| `--interval`, `-i` | string | (none) | Time interval: `1m`, `5m`, `1h` |
| `--limit`, `-n` | int | `10` | Number of groups to show |
| `--output`, `-o` | string | `table` | Output format: `table`, `json` |
| `--db`, `-d` | string | `./data` | Path to the ScoriaDB data directory |

### `serve` – start gRPC server

```
sla serve [flags]
```

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--addr`, `-a` | string | `:50051` | gRPC listen address |
| `--http`, `-h` | string | (none) | HTTP listen address for health checks |

---

## 📄 License

SLA is distributed under the Apache License 2.0. See `LICENSE` for the full text.

---

<div align="center">
  <i>Solid as stone. Light as ash.</i><br><br>
  <img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=12&height=120&section=footer">
</div>