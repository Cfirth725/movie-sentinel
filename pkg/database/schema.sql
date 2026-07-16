-- ====================================================================
-- THE SENTINEL SUITE: UNIFIED MOVIE EXTENSION SCHEMA (V1.0)
-- ====================================================================

-- --------------------------------------------------------------------
--          -- LOCAL USER IDENTITIES (SHARED SUITE ANCHOR) --
-- Stores system account profiles responsible for active media tracking.
-- --------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- --------------------------------------------------------------------
--       -- NORMALIZED MOVIE CATALOG (AUTONOMOUS CACHE LAYER) --
-- Core metadata table tracks presentation titles, release years, and runtimes.
-- --------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS movie_catalog (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    external_id TEXT NOT NULL UNIQUE,        -- TMDB or IMDB identifier
    cache_key TEXT NOT NULL UNIQUE,          -- Normalized lowercase search string key
    title TEXT NOT NULL,                     -- Official presentation title
    release_year INTEGER NOT NULL,
    runtime_minutes INTEGER NOT NULL DEFAULT 120,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- --------------------------------------------------------------------
--              -- ISOLATED MOVIE WATCH LEDGERS --
-- Tracks the times watched, personal ratings, and unified sentiment.
-- --------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS movie_watch_progress (
    user_id INTEGER,
    movie_id INTEGER,
    times_watched INTEGER DEFAULT 1,
    rating INTEGER CHECK(rating >= 0 AND rating <= 10) DEFAULT 0,
    sentiment INTEGER NOT NULL CHECK(sentiment IN (-1, 0, 1)) DEFAULT 0,
    last_watched_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, movie_id),
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY(movie_id) REFERENCES movie_catalog(id) ON DELETE CASCADE
);

-- --------------------------------------------------------------------
--    -- HIGH-VOLUME INGESTION STAGING TABLE (ISOLATED MOVIE SINK) --
-- Staging sandbox to hold parsed raw movie logs before local matching runs.
-- --------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS movie_ingest_staging_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    movie_id TEXT,                           -- External reference if known
    title TEXT NOT NULL,
    release_year INTEGER,
    watched_at DATETIME NOT NULL,
    rating INTEGER DEFAULT 0,
    sentiment INTEGER NOT NULL CHECK (sentiment IN (-1, 0, 1)) DEFAULT 0,
    processed_status TEXT CHECK(processed_status IN ('PENDING', 'PROCESSED', 'FAILED')) DEFAULT 'PENDING',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- --------------------------------------------------------------------
--              -- HIGH-PERFORMANCE QUERY OPTIMIZATIONS --
-- --------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_movie_catalog_lookup ON movie_catalog(cache_key);
CREATE INDEX IF NOT EXISTS idx_movie_progress_user ON movie_watch_progress(user_id);
CREATE INDEX IF NOT EXISTS idx_movie_ingest_status ON movie_ingest_staging_history(processed_status);