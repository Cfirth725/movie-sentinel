package models

import "time"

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
	Rating       int       `json:"rating"`        // Score from 1 to 10
	Sentiment    int       `json:"sentiment"`     // Unified Sentinel Suite metric (-1: Dislike, 0: Neutral, 1: Like)
	LastWatched  time.Time `json:"last_watched_at"`
}

// MovieRecommendationNode wraps dynamic recommendation suggestions populated
// by the shared intelligence engine.
type MovieRecommendationNode struct {
	Rating              int          `json:"rating"` // Relational strength/score
	MediaRecommendation MovieCatalog `json:"media_recommendation"`
}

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
