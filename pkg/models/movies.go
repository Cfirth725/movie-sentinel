// Package models encapsulates the core domain types, bulk payload envelopes,
// API request/response frames, and database transfer objects used throughout the system.
package models

import "time"

// ====================================================================
//          -- CORE SUITE IDENTITY & DATABASE MODELS --
// ====================================================================

// User captures the unified system identity profile mapping shared across the suite.
type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

// MovieCatalog represents the normalized metadata for a unique movie.
// It acts as a local cache layer to shield external TMDB/IMDB API queries.
type MovieCatalog struct {
	ID          int64     `json:"id"`
	ExternalID  string    `json:"external_id"` // E.g., TMDB ID "tt0111161" or raw string ID
	CacheKey    string    `json:"cache_key"`   // Normalized lowercase match title (e.g. "interstellar")
	Title       string    `json:"title"`       // Official presentation title
	ReleaseYear int       `json:"release_year"`
	RuntimeMins int       `json:"runtime_minutes"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UserMovieProgress represents a user's personal engagement with a specific movie.
type UserMovieProgress struct {
	UserID       int64     `json:"user_id"`
	MovieID      int64     `json:"movie_id"`
	TimesWatched int       `json:"times_watched"` // Track rewatches naturally
	Sentiment    int       `json:"sentiment"`     // Unified Sentinel Suite metric (-1: Dislike, 0: Neutral, 1: Like)
	LastWatched  time.Time `json:"last_watched_at"`
}

// ====================================================================
//                  -- INGESTION CHANNEL PAYLOADS --
// ====================================================================

// MovieIngestPayload represents a single unparsed movie record pushed to the ingestion flow.
type MovieIngestPayload struct {
	Username    string    `json:"-"`
	Sentiment   int       `json:"-"`
	MovieTitle  string    `json:"movie_title"`
	ReleaseYear int       `json:"release_year"`
	WatchedAt   time.Time `json:"watched_at"`
}

// MovieImportEnvelope holds a bulk array slice of movies streaming from routers or historical dumps.
type MovieImportEnvelope struct {
	Movies []MovieIngestPayload `json:"movies"`
}

// ====================================================================
//              -- PROGRAMMATIC TASTE ANALYTICS --
// ====================================================================

// MovieRecommendationNode wraps dynamic recommendation suggestions populated
// by the shared intelligence engine.
type MovieRecommendationNode struct {
	MatchStrength       int          `json:"match_strength"` // Computed recommendation weight or confidence
	MediaRecommendation MovieCatalog `json:"media_recommendation"`
}

// MovieAnchor represents a top-tier cinematic entry matching positive sentiment (+1).
type MovieAnchor struct {
	MovieID      int64  `json:"movie_id"`
	ExternalID   string `json:"external_id"`
	Title        string `json:"title"`
	ReleaseYear  int    `json:"release_year"`
	RuntimeMins  int    `json:"runtime_minutes"`
	Sentiment    int    `json:"sentiment"` // 1: Super Thumbs Up 👑
	TimesWatched int    `json:"times_watched"`
}

// MovieTasteProfile aggregates calculated movie statistics, watch runtimes, and catalog anchors.
type MovieTasteProfile struct {
	UserID             int64         `json:"user_id"`
	Username           string        `json:"username"`
	TotalMoviesWatched int           `json:"total_movies_watched"`
	TotalWatchTimeMins int           `json:"total_watch_time_minutes"`
	MasterpieceAnchors []MovieAnchor `json:"masterpiece_anchors"`
	GeneratedAt        time.Time     `json:"generated_at"`
}
