package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseBlogImportMarkdown_Frontmatter(t *testing.T) {
	raw := `---
slug: openrouter-alternatives
title: "OpenRouter Alternatives (2026): Compare AI API Pricing"
description: "Compare OpenMo, OpenRouter, and Portkey token rates and privacy."
locale: en
publish: true
auto_translate: true
---

# OpenRouter Alternatives (2026)

Hello world from **OpenMo**.
`
	item, err := ParseBlogImportMarkdown("ignored.md", raw)
	require.NoError(t, err)
	require.Equal(t, "openrouter-alternatives", item.Slug)
	require.Equal(t, "OpenRouter Alternatives (2026): Compare AI API Pricing", item.Title)
	require.Equal(t, "Compare OpenMo, OpenRouter, and Portkey token rates and privacy.", item.Description)
	require.NotNil(t, item.Locale)
	require.Equal(t, "en", *item.Locale)
	require.NotNil(t, item.Publish)
	require.True(t, *item.Publish)
	require.NotNil(t, item.AutoTranslate)
	require.True(t, *item.AutoTranslate)
	require.True(t, len(item.Markdown) > 0)
	require.NotContains(t, item.Markdown, "auto_translate:")
}

func TestParseBlogImportMarkdown_Fallbacks(t *testing.T) {
	raw := `# DeepSeek API Pricing Guide

> [!NOTE]
> Verified on 2026-12-12.

Compare [DeepSeek V4 Pro](https://openmo.dev/pricing/deepseek) and **Flash** rates per million tokens.
`
	item, err := ParseBlogImportMarkdown("deepseek_api_pricing.md", raw)
	require.NoError(t, err)
	require.Equal(t, "deepseek-api-pricing", item.Slug)
	require.Equal(t, "DeepSeek API Pricing Guide", item.Title)
	require.Equal(t, "Compare DeepSeek V4 Pro and Flash rates per million tokens.", item.Description)
	require.NotNil(t, item.Locale)
	require.Equal(t, "en", *item.Locale)
}

func TestNormalizeBlogImportMode(t *testing.T) {
	m, err := NormalizeBlogImportMode("")
	require.NoError(t, err)
	require.Equal(t, BlogImportModeUpsert, m)

	m, err = NormalizeBlogImportMode("skip")
	require.NoError(t, err)
	require.Equal(t, BlogImportModeSkip, m)

	_, err = NormalizeBlogImportMode("overwrite_all")
	require.ErrorIs(t, err, ErrBlogInvalid)
}
