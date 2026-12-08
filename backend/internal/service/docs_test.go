package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDocsImageReferencesExcludeCodeAndText(t *testing.T) {
	image := uuid.New()
	unused := uuid.New()
	body := "![Screenshot][shot]\n\n[shot]: /api/v1/docs/images/" + image.String() +
		"\n\n`![Code sample](/api/v1/docs/images/" + unused.String() + ")`" +
		"\n\n![Screenshot](/api/v1/docs/images/" + image.String() + ")"
	ids, err := docImageIDs(body)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{image}, ids)
	_, err = docImageIDs("![Bad reference](/api/v1/docs/images/invalid)")
	require.ErrorIs(t, err, ErrDocInvalid)
}

func TestDocsSlugReservesBatchImageGuide(t *testing.T) {
	require.True(t, ValidDocSlug("api-v2"))
	for _, invalid := range []string{"batch-image", "", "../api", "API", "api--guide", "api/guide"} {
		require.False(t, ValidDocSlug(invalid), invalid)
	}
}

type stubDocsSlugsRepo struct {
	DocsRepository
	entries []DocSlugEntry
	err     error
}

func (r stubDocsSlugsRepo) PublicSlugs(context.Context) ([]DocSlugEntry, error) {
	return r.entries, r.err
}

func TestDocsServicePublicSlugs(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	expected := []DocSlugEntry{
		{Slug: "quickstart", UpdatedAt: now},
		{Slug: "authentication", UpdatedAt: now.Add(-time.Hour)},
	}
	svc := NewDocsService(stubDocsSlugsRepo{entries: expected}, nil, nil)
	got, err := svc.PublicSlugs(context.Background())
	require.NoError(t, err)
	require.Equal(t, expected, got)

	boom := errors.New("db unavailable")
	svcErr := NewDocsService(stubDocsSlugsRepo{err: boom}, nil, nil)
	_, err = svcErr.PublicSlugs(context.Background())
	require.ErrorIs(t, err, boom)
}

func TestReplaceDocPlaceholderDomain(t *testing.T) {
	raw := "curl https://your-sub2api.example/v1/models \\\n" +
		"  -H \"Authorization: Bearer YOUR_API_KEY\"\n" +
		"http://your-sub2api.example/v1/chat/completions\n" +
		"Host: your-sub2api.example\n"

	// Replaces https, http, and bare placeholder while preserving YOUR_API_KEY
	got := ReplaceDocPlaceholderDomain(raw, "https://api.openmo.ai/")
	require.NotContains(t, got, "your-sub2api.example")
	require.Contains(t, got, "curl https://api.openmo.ai/v1/models")
	require.Contains(t, got, "https://api.openmo.ai/v1/chat/completions")
	require.Contains(t, got, "Host: api.openmo.ai")
	require.Contains(t, got, "YOUR_API_KEY")

	// Preserves original when baseURL is empty or invalid
	require.Equal(t, raw, ReplaceDocPlaceholderDomain(raw, ""))
	require.Equal(t, raw, ReplaceDocPlaceholderDomain(raw, "javascript:alert(1)"))

	// Priority: api_base_url -> frontend_url -> ""
	require.Equal(t, "https://api.openmo.ai", ResolveDocBaseURL("https://api.openmo.ai/", "https://openmo.ai/"))
	require.Equal(t, "https://openmo.ai", ResolveDocBaseURL("", "https://openmo.ai/"))
	require.Equal(t, "", ResolveDocBaseURL("", ""))
}
