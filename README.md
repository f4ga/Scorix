
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=12&height=200&section=header&text=📊%20Scorix&fontSize=70&fontAlignY=40&animation=fadeIn" alt="Header">
  <img src="https://capsule-render.vercel.app/api?type=rect&color=gradient&customColorList=1&height=60&section=header&text=🔥%20Log%20Analyzer%20powered%20by%20ScoriaDB%20|%20Import%2C%20Query%2C%20Analyze&fontSize=20&fontAlignY=50&animation=twinkling" alt="Subtitle">
  <br><br>

  [![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://go.dev/)
  [![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)

  <br>
  <table align="center" style="font-size: 1.4em; line-height: 2;">
    <tr><td>📖</td><td><a href="#-what-is-scorix">What is Scorix</a></td></tr>
    <tr><td>👥</td><td><a href="#-who-is-it-for">Who is it for</a></td></tr>
    <tr><td>✨</td><td><a href="#-why-scorix">Why Scorix</a></td></tr>
    <tr><td>🧩</td><td><a href="#-features">Features</a></td></tr>
    <tr><td>🚀</td><td><a href="#-quick-start">Quick start</a></td></tr>
    <tr><td>📈</td><td><a href="#-mvp-progress">MVP progress</a></td></tr>
    <tr><td>🗺️</td><td><a href="#-roadmap">Roadmap</a></td></tr>
    <tr><td>📄</td><td><a href="#-license">License</a></td></tr>
    <tr><td>❓</td><td><a href="#-faq">FAQ</a></td></tr>
  </table>
</div>

---

## 📖 What is Scorix?

**Scorix** is a command‑line log analyzer that imports, searches, and aggregates structured and unstructured logs using [ScoriaDB](https://github.com/f4ga/ScoriaDB) as its embedded storage engine. It turns a single binary into a high‑speed log database — no external services, no heavy indexing, just fast prefix scans and flexible filtering.

- **Import** JSON Lines or plain text logs with batch inserts at thousands of records per second.
- **Query** with time ranges, severity levels, message substrings, and arbitrary JSON fields.
- **Aggregate** (coming in v0.2.0) with count, sum, average, and percentiles, grouped by any field.

Scorix demonstrates how ScoriaDB can replace a traditional stack of `grep` + `awk` + `SQLite` for log analysis, while remaining a single static binary.

> The project is in MVP stage. The `import` and `query` commands are fully functional and tested.

---

## 👥 Who is it for?

Scorix is useful for:

- **DevOps and SRE engineers** who need to quickly search and summarize logs on edge servers or local machines.
- **Go developers** who want to embed a log database into their tools without setting up Elasticsearch or Grafana.
- **Anyone who wants to see ScoriaDB in action** — a real‑world example of the embedded KV‑engine with CLI.

---

## ✨ Why Scorix?

| Advantage | What it gives you |
| :--- | :--- |
| **Blazing‑fast import** | Batch inserts through ScoriaDB's `WriteBatch` — up to ~4 000 records/sec on an office laptop. |
| **Database‑backed search** | Prefix `Scan` over sorted keys (`logs:<timestamp>:<uuid>`) makes time‑range queries O(log n). |
| **Rich filtering** | Filter by `level`, `message` content, or any JSON field with operators like `>=` and `!=`. |
| **Multiple output formats** | Table, JSON array, and JSON Lines — ready for further processing or human reading. |
| **Single binary** | No runtime dependencies. ScoriaDB is embedded; the whole tool is one executable. |

---

## 🧩 Features

| Feature | Description | Status |
| :--- | :--- | :--- |
| **Import** | JSON Lines and plain text support, batch writes, progress output | ✅ |
| **Query** | Time range, level, message substring, field conditions | ✅ |
| **Output formats** | `table`, `json`, `jsonl` | ✅ |
| **Relative time** | `-1h`, `-30m`, `-1d`, `-10y` | ✅ |
| **Stats** | Grouping by field, aggregates (count, sum, avg, p50‑p99) | 🛠️  |
| **Live tail** | Follow new records in real time (`query --follow`) | ⏳ |
| **Serve mode** | gRPC/HTTP server for remote access | ⏳ |

---

## 🚀 Quick start

```bash
git clone https://github.com/f4ga/scorix.git && cd scorix
go build -o scorix ./cmd/scorix

# Generate a sample log file (100 JSON lines)
python3 -c "
import json, random
for i in range(100):
    ts = '2026-04-28T10:00:00Z'
    level = random.choice(['INFO','ERROR','DEBUG'])
    msg = f'Event {i}'
    print(json.dumps({'timestamp': ts, 'level': level, 'message': msg}))
" > test.jsonl

# Import and query
./scorix import test.jsonl
./scorix query -n 5 -o table
./scorix query -l ERROR -n 5
./scorix query -m "Event 50"
./scorix query -w "level=INFO" -n 5
```

---

## 📈 MVP progress

| Command | Status |
| :--- | :--- |
| `import` | ✅ Done |
| `query` | ✅ Done |
| `query --follow` | ⏳ |
| `stats` | 🛠️ |
| `serve` | ⏳ |

---

## 📄 License

Scorix is distributed under the Apache License 2.0.  
See [LICENSE](LICENSE) for the full text.

It is built on top of [ScoriaDB](https://github.com/f4ga/ScoriaDB), an embedded KV‑database also licensed under Apache 2.0.

---

## ❓ FAQ

### 1. Why not just use grep?  
`grep` scans every file linearly. Scorix stores logs sorted by timestamp and uses prefix `Scan` — time‑range queries are O(log n), not O(n).

### 2. How is Scorix different from ELK / Loki?  
Scorix is a single binary. It doesn’t require a separate database, indexer, or web server. Ideal for edge servers, development machines, and small to medium log volumes.

### 3. Can I use Scorix from Python or other languages?  
Yes — when the `serve` mode is ready (v0.3.0), it will expose a gRPC API that any language can call.

### 4. What happens if the machine crashes during import?  
ScoriaDB’s WAL and Manifest guarantee that acknowledged writes are not lost. The database will recover to a consistent state on restart.

### 5. How can I help?  
⭐ Star the repo, report bugs in Issues, or submit pull requests. All contributions are welcome!