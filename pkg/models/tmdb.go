// Package models encapsulates the core domain types, bulk payload envelopes,
// API request/response frames, and database transfer objects used throughout the system.
package models

// ====================================================================
//             -- UPSTREAM TMDB SEARCH DATA SHAPES --
// ====================================================================

// TmdbMovieSearchRow handles an individual structural movie result from a search query.
type TmdbMovieSearchRow struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	OriginalTitle string `json:"original_title"`
	ReleaseDate   string `json:"release_date"`
}

// TmdbMovieSearchEnvelope handles the top-level pagination array returned from an HTTP search.
type TmdbMovieSearchEnvelope struct {
	Page         int                  `json:"page"`
	Results      []TmdbMovieSearchRow `json:"results"`
	TotalPages   int                  `json:"total_pages"`
	TotalResults int                  `json:"total_results"`
}

// ====================================================================
//             -- UPSTREAM TMDB DETAIL DATA SHAPES --
// ====================================================================

// TmdbMovieDetails handles the targeted response when querying a specific movie ID.
type TmdbMovieDetails struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Overview    string `json:"overview"`
	ReleaseDate string `json:"release_date"`
	Runtime     int    `json:"runtime"` // Runtime in minutes (e.g., 169)
	Status      string `json:"status"`  // E.g., "Released", "In Production"
	IMDB_ID     string `json:"imdb_id"` // Fallback persistent standard ID (e.g. "tt0111161")
}
