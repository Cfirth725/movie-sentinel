// Package intelligence handles out-of-band computations for taste profile anchors,
// watch progress completion metrics, and shared movie recommendation vectors.
package intelligence

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/Cfirth725/movie-sentinel/pkg/models"
)

// ====================================================================
//              -- CORE ANALYTICAL INTELLIGENCE SERVICE --
// ====================================================================

// IntelligenceEngine orchestrates the retrieval and mapping of raw database
// tracking ledgers into programmatic taste profile metrics.
type IntelligenceEngine struct {
	db *sql.DB
}

// NewIntelligenceEngine instantiates a new calculations service handle.
func NewIntelligenceEngine(db *sql.DB) *IntelligenceEngine {
	return &IntelligenceEngine{db: db}
}

// GenerateTasteProfile compiles total runtimes, aggregates key metrics,
// and resolves cinematic masterpiece anchors using the strict 3-tier sentiment system.
func (ie *IntelligenceEngine) GenerateTasteProfile(userID int64, username string) (*models.MovieTasteProfile, error) {
	slog.Info("[REALTIME] Generating programmatic taste profile context...",
		"subsystem", "intelligence",
		"user_id", userID,
		"username", username,
	)

	// 1. Fetch Masterpiece Anchors strictly using positive sentiment (+1)
	anchorQuery := `
		SELECT c.id, c.external_id, c.title, c.release_year, c.runtime_minutes, p.sentiment, p.times_watched
		FROM movie_watch_progress p
		JOIN movie_catalog c ON p.movie_id = c.id
		WHERE p.user_id = ? AND p.sentiment = 1
		ORDER BY p.last_watched_at DESC;`

	rows, err := ie.db.Query(anchorQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to gather cinematic masterpiece anchors: %w", err)
	}
	defer rows.Close()

	var anchors []models.MovieAnchor
	for rows.Next() {
		var a models.MovieAnchor
		err := rows.Scan(
			&a.MovieID,
			&a.ExternalID,
			&a.Title,
			&a.ReleaseYear,
			&a.RuntimeMins,
			&a.Sentiment,
			&a.TimesWatched,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan movie anchor row: %w", err)
		}
		anchors = append(anchors, a)
	}

	// 2. Query overall watching volume metrics (counting unique views, excluding dislikes/dropped movies)
	var totalMoviesWatched int
	var totalWatchTimeMins int

	statsQuery := `
		SELECT COUNT(*), COALESCE(SUM(c.runtime_minutes * p.times_watched), 0)
		FROM movie_watch_progress p
		JOIN movie_catalog c ON p.movie_id = c.id
		WHERE p.user_id = ? AND p.sentiment >= 0;`

	err = ie.db.QueryRow(statsQuery, userID).Scan(&totalMoviesWatched, &totalWatchTimeMins)
	if err != nil {
		return nil, fmt.Errorf("failed to compile overall movie metrics: %w", err)
	}

	slog.Info("[OK] Taste profile compilation complete",
		"subsystem", "intelligence",
		"user_id", userID,
		"anchors_found", len(anchors),
		"total_minutes", totalWatchTimeMins,
	)

	return &models.MovieTasteProfile{
		UserID:             userID,
		Username:           username,
		TotalMoviesWatched: totalMoviesWatched,
		TotalWatchTimeMins: totalWatchTimeMins,
		MasterpieceAnchors: anchors,
		GeneratedAt:        time.Now(),
	}, nil
}
