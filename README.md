# 🎬 Movie Sentinel 
An independent, offline-first background service and REST API built in Go. It operates on local home lab hardware to aggregate, normalize, and track standalone cinematic consumption for multiple isolated user profiles.

This repository serves as an integral component of **The Sentinel Suite**—a tri-repository microservice architecture designed to share a single data backend via infrastructure configuration rather than tightly coupled code.

---

## 🏗️ The Sentinel Suite Architecture
```
┌───────────────────────────────────────────────────┐
│            Media Sentinel (Future UI)             │
└──────────────────────────┬────────────────────────┘
                           │ (Aggregates API Feeds)
  ┌────────────────────────┼────────────────────────┐
  ▼                        ▼                        ▼
┌────────────────┐ ┌───────────────┐ ┌────────────────┐
│ Anime Sentinel │ │  TV Sentinel  │ │ Movie Sentinel │
│   (Repo #1)    │ │   (Repo #2)   │ │   (Repo #3)    │
└───────┬────────┘ └──────┬────────┘ └───────┬────────┘
        │                 │                  │
   └────────────────────┐ │ ┌──────────────────────┘
					    ▼ ▼ ▼
		┌───────────────────────────────────┐
		│      shared-sentinel-data/        │
		│        sentinel_suite.db          │
		└───────────────────────────────────┘
```

## Core Philosophy & Constraints
1. **Zero External Dependencies:** Built strictly using the Go standard library (`net/http`, `slog`, `regexp`, `database/sql`) to minimize container footprint and maximize execution velocity.
2. **Intentional 3-Tier Sentiment Tracking:** Replaces complex, automated completion depth formulas with an explicit, high-signal rating matrix optimized for one-shot cinematic experiences:
   * `+1` (Super Thumbs Up 👑): Masterpiece profile anchors for heavy recommendation weighting.
   * ` 0` (Thumbs Up 👍): Standard positive validation for general enjoyment metrics.
   * `-1` (Thumbs Down 👎): Critical negative validation or explicitly dropped films.
3. **Decoupled Data Infrastructure:** Configuration parameters point to a central, un-tracked SQLite file using Write-Ahead Logging (`WAL` mode) to allow multi-process concurrency across the suite.

---

## 🛠️ Tech Stack & Runtime
* **Language Runtime:** Go 1.22+ (Enhanced standard routing patterns)
* **Database Engine:** SQLite 3 via `github.com/mattn/go-sqlite3`
* **Metadata Authority:** TMDB (The Movie Database) API
* **Deployment Target:** Docker Multi-stage scratch container on the Milford Node

---

## 📂 System Topology
```text
movie-sentinel/
├── cmd/
│   └── server/
│       └── main.go       # HTTP Router & dependency injection entry point
├── pkg/
│   ├── database/
│   │   ├── db.go         # SQLite connection layer & WAL configuration
│   └── parser/
│       └── normalizer.go # Standalone film text cleansing & year extraction
├── config.json           # Local execution configuration
└── README.md             # Project roadmap & technical specification
```

## 🗺️ Project Roadmap
### Phase 1: Core Scaffolding & Infrastructure (In Progress)
- [ ] Establish isolated repository workspace and module layout (`go mod init movie-sentinel`).
- [ ] Construct standard library network health router loop on custom port `8094`.
- [ ] Configure local environment bridging via `config.json` targeting the shared database file.

### Phase 2: Cinematic Parsing & Sentiment Mapping
- [ ] Author text normalizer to isolate base film names and safely extract theatrical release years from raw title tokens.
- [ ] Build a strict data access layer validation engine to enforce the integer boundary constraint (`[-1, 0, 1]`) for incoming sentiment payloads.
- [ ] Model core data access objects (DAOs) inside `pkg/models`.

### Phase 3: Historical Backlogs & Co-Viewing Insights
- [ ] Build high-volume asynchronous ingestion routes utilizing buffered Go channels (`chan`) to process large historical film data dumps.
- [ ] Implement the cinematic joint-viewing recommendation endpoint (`GET /api/v1/recommendations/shared`) utilizing clean relational integer arithmetic aggregation.