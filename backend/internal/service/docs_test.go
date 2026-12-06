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
