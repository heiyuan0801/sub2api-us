package web

import "net/http"

// PageMetadata customizes the initial HTML head and optional semantic body snapshot for an SPA route.
type PageMetadata struct {
	Status      int // Optional HTTP status for a missing or temporarily unavailable public page.
	Title       string
	Description string
	NoIndex     bool
	Language    string
	SiteURL     string
	Canonical   string
	RSSURL      string
	Alternates  []seoAlternate
	OpenGraph   *seoOpenGraph
	Structured  []byte
	BodyHTML    string
}

type PageMetadataProvider func(*http.Request) (PageMetadata, bool)
