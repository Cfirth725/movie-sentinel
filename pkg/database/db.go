package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/Cfirth725/movie-sentinel/pkg/models"
	_ "github.com/mattn/go-sqlite3"
)

// ====================================================================
//       -- SYSTEM CONFIGURATION MODELS & UTILITIES --
// ====================================================================

// Config holds local environments parameters for database file-locks
// and server port configurations.
type Config struct {
	Port         string `json:"PORT"`
	DatabasePath string `json:"DATABASE_PATH"`
	WALMode      bool   `json:"SQLITE_WAL_MODE"`
}

// LoadConfig reads configuration parameters from a local JSON file.
func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var config Config
	if err := json.NewDecoder(file).Decode(&config); err != nil {
		return nil, fmt.Errorf("failed to decode system config JSON: %w", err)
	}
	return &config, nil
}

// ====================================================================
//          -- DATABASE INITIALIZATION ENGINE --
// ====================================================================

// InitDatabase establishes an optimized connection pool to our SQLite instance,
// optionally activating Write-Ahead-Logging (WAL) mode to protect concurrent access.
func InitDatabase(dbPath string, useWAL bool) (*sql.DB, error) {
	slog.Debug("[INIT] Establishing native SQLite connection channel", "path", dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database file: %w", err)
	}

	// Guard connection configuration limits to prevent multi-process locking on SQLite
	db.SetMaxOpenConns(1)

	if useWAL {
		slog.Debug("[INIT] Enabling High-Concurrency Write-Ahead-Logging (WAL) mode")
		if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
			return nil, fmt.Errorf("failed to activate write-ahead-logging (WAL): %w", err)
		}
	}

	return db, nil
}

// ====================================================================
//          -- DATABASE ACCESS OBJECTS (DAOs) --
// ====================================================================

// GetMovieByTitle queries the movie_catalog cache using case-insensitive loose title matching.
// Returns a pointer to models.MovieCatalog, or nil if no local cache hit is scored.
func GetMovieByTitle(db *sql.DB, cleanTitle string) (*models.MovieCatalog, error) {
	query := `
		SELECT id, external_id, title, release_year, runtime_minutes, updated_at
		FROM movie_catalog
		WHERE LOWER(cache_key) = LOWER(?) OR LOWER(title) = LOWER(?)
		LIMIT 1;`

	var m models.MovieCatalog
	var updatedAtStr string

	err := db.QueryRow(query, cleanTitle, cleanTitle).Scan(
		&m.ID,
		&m.ExternalID,
		&m.Title,
		&m.ReleaseYear,
		&m.RuntimeMins,
		&updatedAtStr,
	)
	if err == sql.ErrNoRows {
		slog.Debug("[REALTIME] Cache MISS: Storage catalog search scored zero hits", "title", cleanTitle)
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("local movie catalog cache lookup failed: %w", err)
	}

	// Parse custom date strings safely
	t, err := time.Parse(time.RFC3339, updatedAtStr)
	if err == nil {
		m.UpdatedAt = t
	} else {
		m.UpdatedAt = time.Now()
	}

	slog.Info("[REALTIME] Cache HIT: Storage catalog cache verified. Bypassing upstream networking.",
		"catalog_id", m.ID,
		"title", m.Title,
	)

	return &m, nil
}

// InsertMovieCatalog populates the localized movie cache layer with data fetched from upstream.
func InsertMovieCatalog(db *sql.DB, externalID, cacheKey, title string, releaseYear, runtimeMins int) (int64, error) {
	query := `
		INSERT INTO movie_catalog (external_id, cache_key, title, release_year, runtime_minutes, updated_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(external_id) DO UPDATE SET
			cache_key = COALESCE(movie_catalog.cache_key, excluded.cache_key),
			title = excluded.title,
			release_year = excluded.release_year,
			runtime_minutes = excluded.runtime_minutes,
			updated_at = CURRENT_TIMESTAMP;`

	normalizedKey := strings.ToLower(cacheKey)

	res, err := db.Exec(query, externalID, normalizedKey, title, releaseYear, runtimeMins)
	if err != nil {
		return 0, fmt.Errorf("failed to upsert movie metadata: %w", err)
	}

	// Retrieve the generated primary key safely
	id, err := res.LastInsertId()
	if err != nil {
		// Fallback: fetch manually if driver doesn't support direct response
		var actualID int64
		fallbackQuery := `SELECT id FROM movie_catalog WHERE external_id = ? LIMIT 1;`
		if err := db.QueryRow(fallbackQuery, externalID).Scan(&actualID); err != nil {
			return 0, fmt.Errorf("failed to retrieve movie ID on fallback scan: %w", err)
		}
		id = actualID
	}

	slog.Info("[REALTIME] Cache POPULATE: Saved localized catalog instance",
		"catalog_id", id,
		"title", title,
		"external_id", externalID,
	)

	return id, nil
}

// GetUserMovieProfiles compiles watch progress and engagement statistics for a user's movie history.
func GetUserMovieProfiles(db *sql.DB, userID int64) ([]models.UserMovieProgress, error) {
	query := `
		SELECT movie_id, times_watched, rating, sentiment, last_watched_at
		FROM movie_watch_progress
		WHERE user_id = ?;`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve user movie watch progress records: %w", err)
	}
	defer rows.Close()

	var logs []models.UserMovieProgress
	for rows.Next() {
		var log models.UserMovieProgress
		var lastWatchedStr string

		err := rows.Scan(&log.MovieID, &log.TimesWatched, &log.Rating, &log.Sentiment, &lastWatchedStr)
		if err != nil {
			return nil, fmt.Errorf("failed to scan movie progress row: %w", err)
		}

		t, err := time.Parse(time.RFC3339, lastWatchedStr)
		if err == nil {
			log.LastWatched = t
		} else {
			log.LastWatched = time.Now()
		}

		log.UserID = userID
		logs = append(logs, log)
	}

	slog.Debug("[REALTIME] Compiled user watch profile data set",
		"user_id", userID,
		"profile_records_count", len(logs),
	)

	return logs, nil
}
