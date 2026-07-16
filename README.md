# 🎬 Movie Sentinel
An independent, offline-first background service and REST API built in Go. It operates on local home lab hardware to aggregate, normalize, and track standalone cinematic consumption for multiple isolated user profiles.

This repository serves as an integral component of **The Sentinel Suite**—a tri-repository microservice architecture designed to share a single data backend via infrastructure configuration rather than tightly coupled code.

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

## Concurrent Background Processing Flow & Stampede Mitigation
```
[Gateway Intake]
 │  POST /api/v1/ingest (Sub-2ms validation)
 ▼
[Buffered Channel]
 │  Capacity: 10,000 tasks
 ▼
[Worker Routine Pool]
 │  4 Parallel Goroutines draining the channel
 ▼
[Step 1: Staging Log]
 │  Commit raw entry directly to 'movie_ingest_staging_history'
 ▼
[Step 2: Read-Through Cache Lookup]
 │  Check local 'movie_catalog' table via CacheKey or Title (case-insensitive)
 │
 ├───► (Cache HIT) ─────────────────────────────────────────────────┐
 │                                                                  │
 └───► (Cache MISS)                                                 │
       ▼                                                            │
 [Step 3: Double-Check Verification]                                │
       │  Query local DB catalog one more time                      │
       │                                                            │
       ├───► (Stampede Mitigated: HIT) ─────────────────────────────┤
       │                                                            │
       └───► (True Miss: Hit Network)                               │
             ▼                                                      │
       [TMDB REST API v4]                                           │
             │  Outbound query dispatch                             │
             ▼                                                      │
       [Cache Populate Layer]                                       │
             │  Insert fresh movie metadata row                     │
             ▼                                                      │
 [Update Progress State Engine] ────────────────────────────────────┴─► [Movie Watch Progress Ledger]
```

## Core Philosophy & Constraints
1. **Zero External Runtime Dependencies:** Built strictly using the Go standard library (`net/http`, `slog`, `database/sql`, `sync/atomic`) to minimize container footprint and maximize execution velocity.
2. **Intentional 3-Tier Sentiment Tracking:** Replaces complex, automated completion depth formulas with an explicit, high-signal rating matrix optimized for one-shot cinematic experiences:
    - `+1` (Super Thumbs Up 👑): Masterpiece profile anchors for heavy recommendation weighting.
    - `0` (Thumbs Up 👍): Standard positive validation for general enjoyment metrics.
    - `-1` (Thumbs Down 👎): Critical negative validation or explicitly dropped films.
3. **Decoupled Data Infrastructure:** Configuration parameters point to a central, un-tracked SQLite file using Write-Ahead Logging (`WAL` mode) to allow multi-process concurrency across the suite.
4. **Structured DevOps Telemetry:** Built with consistent, scannable log tokens (`[INIT]`, `[REALTIME]`, `[OK]`, `[ERROR]`, `[SHUTDOWN]`) for clean, production-grade terminal visibility.
5. **Graceful Pipeline Teardown:** Listens explicitly for OS lifecycle interrupts (`SIGINT`, `SIGTERM`). On capture, the API gateway locks down instantly, background workers fully drain existing channels, and SQLite connection pools execute an exclusive final checkpoint—collapsing active disk fragments cleanly.

## 🛠️ Tech Stack & Runtime
- **Language Runtime:** Go 1.24+ (Native structured logging, atomic concurrency primitives, and enhanced HTTP routing)
- **Database Engine:** SQLite 3 via `github.com/mattn/go-sqlite3`
- **Metadata Authority:** TMDB (The Movie Database) API via Header-Based Bearer Token Auth
- **Deployment Target:** Docker Multi-stage scratch container on the Milford Node

## 📂 System Topology
```
movie-sentinel/
├── cmd/
│   └── server/
│       └── main.go          # HTTP Router, telemetry initialization, & application entry point
├── pkg/
│   ├── database/
│   │   ├── db.go            # SQLite connection layer, WAL handlers, and core database DAOs
│   │   └── schema.sql       # Relational schema extension rules & staging configurations
│   ├── ingest/
│   │   └── engine.go        # Asynchronous worker pools, buffer queues, & HTTP gateway routines
│   ├── metadata/
│   │   └── client.go        # Outbound TMDB REST client featuring authenticated bearer contexts
│   ├── models/
│   │   ├── tmdb.go          # Upstream REST API JSON DTO payload data shapes
│   │   └── movies.go        # Local domain core, analytical, and ingestion transaction models
│   └── parser/
│       └── regex.go         # Regex-based movie title normalizer & year extraction engine
├── config.json              # Local execution configurations (Port, path targets, secret auth strings)
└── README.md                # Project roadmap & technical specification
```

## 🗺️ Project Roadmap
### Phase 1: Core Scaffolding & Infrastructure (Completed)
- [x] Establish isolated repository workspace and module layout (`go mod init movie-sentinel`).
- [x] Construct standard library network health router loop on custom port architectures (`8094`).
- [x] Configure local environment bridging via `config.json` targeting the shared database file.

### Phase 2: Metadata Matching & Parsing (Completed)
- [x] Author regex title normalizer to cleanly strip structural tokens and isolate base movie names.
- [x] Build robust database schema extensions omitting strict status constraints for crowd-sourced metadata resilience.
- [x] Model core data access objects (DAOs) and wire shapes separated across cleanly mapped package structures.
- [x] Implement outbound REST pipeline with robust 10-second thread protection timeouts and header injection profiles.

### Phase 3: Ingestion Channels & Background Orchestrator Engine (Completed)
- [x] Build a high-volume, non-blocking asynchronous ingestion route utilizing a 10,000-capacity buffered channel to absorb tracking data.
- [x] Construct a concurrent background worker routine pool (4 workers) to process ingested payloads out-of-band using method receiver patterns.
- [x] Integrate a lock-free **Double-Check Mechanism** to dynamically eliminate cache stampedes over concurrent ingestion bursts.
- [x] Introduce an **OS Signal Interceptor** to safely close background processes and enforce explicit SQLite WAL log file collapse during server shutdowns.

### Phase 4: Taste Analytical Intelligence (In Progress)
- [x] Establish database DAO functions to compile watch metrics and total runtime volume.
- [x] Expose an analytical intelligence endpoint (`GET /api/v1/analytics/taste`) to resolve movie-specific preference anchors.
- [x] Implement lightweight cinematic intelligence engine using strict 3-tier sentiment system.
- [ ] Implement a cinematic joint-viewing recommendation endpoint (`GET /api/v1/recommendations/shared`) utilizing clean relational integer arithmetic aggregation.

### Phase 5: Containerization & Code Standardization (Pending)
- [ ] Refactor legacy files to conform to the standardized repository code guide.
- [ ] Author a multi-stage, scratch-based `Dockerfile` optimized for local home lab deployment.
