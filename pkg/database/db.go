// Package database manages persistent SQLite transaction handles, configurations,
// and domain-specific data access objects across the tracking suite.
package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/Cfirth725/movie-sentinel/pkg/models"
	_ "github.com/mattn/go-sqlite3"
)

// ====================================================================
//       -- SUBSYSTEM CONFIGURATION & BOOTSTRAPPING ENGINE --
// ====================================================================

// Config holds local environment parameters parsed from disk.
type Config struct {
	Port         string `json:"PORT"`
	DatabasePath string `json:"DATABASE_PATH"`
	WALMode      bool   `json:"SQLITE_WAL_MODE"`
}

// LoadConfig opens a target JSON file and decodes its environment properties.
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

// InitDatabase opens a persistent connection handle to the target SQLite file,
// forces Write-Ahead Logging concurrency parameters, and executes table scaffolding.
func InitDatabase(dbPath string, schemaPath string) (*sql.DB, error) {
	slog.Info("[INIT] Initializing persistent storage subsystem...",
		"subsystem", "database",
		"target_path", dbPath,
	)

	// Open SQLite with performance-tuned defaults for local systems matching the suite
	connStr := dbPath + "?_journal_mode=WAL&_sync=NORMAL&_foreign_keys=on"
	db, err := sql.Open("sqlite3", connStr)
	if err != nil {
		slog.Error("[ERROR] Failed to establish physical database transport layer pointer",
			"subsystem", "database",
			"error", err.Error(),
		)
		return nil, fmt.Errorf("failed to open persistent database instance: %w", err)
	}

	// Guard connection configuration limits to prevent multi-process locking on SQLite
	db.SetMaxOpenConns(1)

	// Verify database connection is alive before launching migrations
	if err := db.Ping(); err != nil {
		slog.Error("[ERROR] Persistent connection verification ping failed",
			"subsystem", "database",
			"error", err.Error(),
		)
		db.Close()
		return nil, fmt.Errorf("database ping validation failure: %w", err)
	}

	slog.Info("[INIT] Storage connection verified, synchronizing schema extension layers",
		"subsystem", "database",
		"schema_path", schemaPath,
	)

	// Read local schema file rules
	schemaBytes, err := os.ReadFile(schemaPath)
	if err != nil {
		slog.Error("[ERROR] Failed to read schema file map from persistent disk storage",
			"subsystem", "database",
			"schema_path", schemaPath,
			"error", err.Error(),
		)
		db.Close()
		return nil, fmt.Errorf("failed to load schema execution instructions from target file: %w", err)
	}

	// Execute schema migration
	if _, err := db.Exec(string(schemaBytes)); err != nil {
		slog.Error("[ERROR] Failed to execute relational schema synchronization scripts",
			"subsystem", "database",
			"error", err.Error(),
		)
		db.Close()
		return nil, fmt.Errorf("failed to apply schema extension parameters to database file: %w", err)
	}

	slog.Info("[OK] Database engine layout verified, active suite tracking extensions initialized",
		"subsystem", "database",
	)
	return db, nil
}

// ====================================================================
//          -- DATABASE ACCESS OBJECTS (DAO LAYER) --
// ====================================================================

// GetUserByUsername checks the shared database identity table for an active account profile.
// It returns a nil model pointer if the user account record does not exist.
func GetUserByUsername(db *sql.DB, username string) (*models.User, error) {
	var user models.User
	query := `SELECT id, username, created_at FROM users WHERE username = ?;`

	err := db.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Return explicit nil safely if profile is missing
		}
		slog.Error("[ERROR] Identity catalog verification lookup query execution error",
			"subsystem", "database",
			"target_username", username,
			"error", err.Error(),
		)
		return nil, fmt.Errorf("failed to execute username identity scan transaction: %w", err)
	}

	return &user, nil
}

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
	if errors.Is(err, sql.ErrNoRows) {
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
		VALUES (?, LOWER(?), ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(external_id) DO UPDATE SET
			cache_key = COALESCE(movie_catalog.cache_key, excluded.cache_key),
			title = excluded.title,
			release_year = excluded.release_year,
			runtime_minutes = excluded.runtime_minutes,
			updated_at = CURRENT_TIMESTAMP;`

	res, err := db.Exec(query, externalID, cacheKey, title, releaseYear, runtimeMins)
	if err != nil {
		slog.Error("[ERROR] Upstream provider metadata cache persistence operation failed",
			"subsystem", "database",
			"external_id", externalID,
			"cache_key", cacheKey,
			"error", err.Error(),
		)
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
		SELECT movie_id, times_watched, sentiment, last_watched_at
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

		// Scan directly into the updated struct fields
		err := rows.Scan(&log.MovieID, &log.TimesWatched, &log.Sentiment, &lastWatchedStr)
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
