// Package parser handles raw file parsing engines, textual normalization algorithms,
// and sequence extraction patterns for processing media ingestion entries.
package parser

import (
	"regexp"
	"strconv"
	"strings"
)

// NormalizedMovieMedia encapsulates the clean title and optional release year extracted from raw data.
type NormalizedMovieMedia struct {
	BaseTitle   string
	ReleaseYear int
}

// ====================================================================
//              -- COMPILED SEQUENCE MATCH PATTERNS (REGEX) --
// ====================================================================

var (
	// yearRegex matches years between 1900 and 2099 bracketed by standard separators
	yearRegex = regexp.MustCompile(`[\s._()-]+((?:19|20)\d{2})`)

	// junkRegex mandates strict word boundaries (\b) so it won't clip letters inside real words.
	// Tailored specifically for movie scene releases, including resolutions, HDR, and audio codecs.
	junkRegex = regexp.MustCompile(`(?i)\b(?:\d{3,4}p|2160p|1080p|720p|bluray|brrip|dvdrip|web-dl|webrip|hdtv|x26[45]|hevc|hdr|uhd|remux|atmos|dd5\.1|dual-audio|amzn|nf)\b.*`)
)

// ====================================================================
//              -- PUBLIC TEXTUAL NORMALIZATION LOGIC --
// ====================================================================

// NormalizeMovieEntry parses a raw incoming movie title string, stripping rip tags and isolating release years.
func NormalizeMovieEntry(rawTitle string) NormalizedMovieMedia {
	cleaned := rawTitle
	releaseYear := 0

	// 1. Locate and extract the release year if present
	if loc := yearRegex.FindStringSubmatchIndex(cleaned); loc != nil {
		if yr, err := strconv.Atoi(cleaned[loc[2]:loc[3]]); err == nil {
			releaseYear = yr
		}
		// Strip the year and everything after it to clean up metadata noise
		cleaned = cleaned[:loc[0]]
	}

	// 2. Clean up formatting delimiters
	cleaned = strings.ReplaceAll(cleaned, ".", " ")
	cleaned = strings.ReplaceAll(cleaned, "_", " ")

	// 3. Strip general scene release junk
	cleaned = junkRegex.ReplaceAllString(cleaned, "")

	// 4. Perform final trimming pass
	cleaned = strings.TrimSpace(cleaned)
	cleaned = strings.TrimFunc(cleaned, func(r rune) bool {
		return r == '-' || r == ':' || r == ',' || r == '(' || r == ')' || r == '[' || r == ']'
	})
	cleaned = strings.TrimSpace(cleaned)

	return NormalizedMovieMedia{
		BaseTitle:   cleaned,
		ReleaseYear: releaseYear,
	}
}
