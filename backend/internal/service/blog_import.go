package service

import (
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxBlogImportBatchSize = 50
	MaxBlogImportBodyBytes = 6 << 20 // 6 MiB
)

type BlogImportMode string

const (
	BlogImportModeUpsert     BlogImportMode = "upsert"
	BlogImportModeSkip       BlogImportMode = "skip"
	BlogImportModeCreateOnly BlogImportMode = "create_only"
)

func NormalizeBlogImportMode(raw string) (BlogImportMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", string(BlogImportModeUpsert):
		return BlogImportModeUpsert, nil
	case string(BlogImportModeSkip):
		return BlogImportModeSkip, nil
	case string(BlogImportModeCreateOnly):
		return BlogImportModeCreateOnly, nil
	default:
		return "", ErrBlogInvalid
	}
}

type BlogImportMarkdownFile struct {
	Filename string `json:"filename,omitempty"`
	Content  string `json:"content"`
}

type BlogImportItem struct {
	Slug          string  `json:"slug"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	Locale        *string `json:"locale,omitempty"`
	CoverImage    *string `json:"cover_image,omitempty"`
	Markdown      string  `json:"markdown"`
	Publish       *bool   `json:"publish,omitempty"`
	AutoTranslate *bool   `json:"auto_translate,omitempty"`
}

type BlogImportRequest struct {
	Mode          string                   `json:"mode,omitempty"`
	Publish       bool                     `json:"publish,omitempty"`
	AutoTranslate bool                     `json:"auto_translate,omitempty"`
	Posts         []BlogImportItem         `json:"posts,omitempty"`
	MarkdownFiles []BlogImportMarkdownFile `json:"markdown_files,omitempty"`
}

type BlogImportItemResult struct {
	Index              int    `json:"index"`
	Slug               string `json:"slug"`
	Title              string `json:"title,omitempty"`
	ID                 int64  `json:"id,omitempty"`
	Revision           int64  `json:"revision,omitempty"`
	Action             string `json:"action"` // created | updated | skipped | failed
	Published          bool   `json:"published,omitempty"`
	TranslationsQueued bool   `json:"translations_queued,omitempty"`
	Error              string `json:"error,omitempty"`
	TranslationError   string `json:"translation_error,omitempty"`
}

type BlogImportSummary struct {
	Mode               BlogImportMode         `json:"mode"`
	Total              int                    `json:"total"`
	Created            int                    `json:"created"`
	Updated            int                    `json:"updated"`
	Skipped            int                    `json:"skipped"`
	Failed             int                    `json:"failed"`
	Published          int                    `json:"published"`
	TranslationsQueued int                    `json:"translations_queued"`
	Results            []BlogImportItemResult `json:"results"`
}

// ParseBlogImportMarkdown parses a Markdown document with optional YAML frontmatter
// (slug, title, description, locale, publish/published, auto_translate) into a BlogImportItem.
func ParseBlogImportMarkdown(filename, raw string) (BlogImportItem, error) {
	cleaned := strings.TrimPrefix(raw, "\uFEFF")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", "\n")
	cleaned = strings.ReplaceAll(cleaned, "\r", "\n")

	if !utf8.ValidString(cleaned) || strings.ContainsRune(cleaned, 0) {
		return BlogImportItem{}, ErrBlogInvalid
	}

	meta, body := splitMarkdownFrontmatter(cleaned)
	body = strings.TrimSpace(body)

	item := BlogImportItem{
		Slug:        strings.TrimSpace(meta["slug"]),
		Title:       strings.TrimSpace(meta["title"]),
		Description: strings.TrimSpace(meta["description"]),
		Markdown:    body,
	}

	if loc := normalizeImportLocale(meta["locale"]); loc != "" {
		item.Locale = &loc
	} else if loc := normalizeImportLocale(meta["lang"]); loc != "" {
		item.Locale = &loc
	}

	if b, ok := parseImportBool(meta["publish"]); ok {
		item.Publish = &b
	} else if b, ok := parseImportBool(meta["published"]); ok {
		item.Publish = &b
	}

	if b, ok := parseImportBool(meta["auto_translate"]); ok {
		item.AutoTranslate = &b
	} else if b, ok := parseImportBool(meta["autoTranslate"]); ok {
		item.AutoTranslate = &b
	}

	if item.Title == "" {
		item.Title = extractFirstMarkdownHeading(body)
	}
	if item.Slug == "" {
		if filename != "" {
			stem := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
			item.Slug = slugifyBlogImport(stem)
		}
		if item.Slug == "" && item.Title != "" {
			item.Slug = slugifyBlogImport(item.Title)
		}
	}
	if item.Description == "" {
		item.Description = extractFirstMarkdownParagraph(body, 280)
	}
	if item.Locale == nil {
		defaultLocale := "en"
		item.Locale = &defaultLocale
	}
	return item, nil
}

func (r BlogImportRequest) ResolveItems() ([]BlogImportItem, error) {
	total := len(r.Posts) + len(r.MarkdownFiles)
	if total == 0 || total > MaxBlogImportBatchSize {
		return nil, ErrBlogInvalid
	}
	items := make([]BlogImportItem, 0, total)
	for _, p := range r.Posts {
		item := p
		if item.Locale != nil {
			norm := normalizeImportLocale(*item.Locale)
			if norm == "" {
				item.Locale = nil
			} else {
				item.Locale = &norm
			}
		}
		if item.Title == "" && item.Markdown != "" {
			item.Title = extractFirstMarkdownHeading(item.Markdown)
		}
		if item.Slug == "" && item.Title != "" {
			item.Slug = slugifyBlogImport(item.Title)
		}
		if item.Description == "" && item.Markdown != "" {
			item.Description = extractFirstMarkdownParagraph(item.Markdown, 280)
		}
		items = append(items, item)
	}
	for _, f := range r.MarkdownFiles {
		parsed, err := ParseBlogImportMarkdown(f.Filename, f.Content)
		if err != nil {
			return nil, err
		}
		items = append(items, parsed)
	}
	return items, nil
}

func splitMarkdownFrontmatter(content string) (map[string]string, string) {
	meta := map[string]string{}
	trimmed := strings.TrimLeft(content, "\n")
	if !strings.HasPrefix(trimmed, "---\n") {
		return meta, content
	}
	rest := trimmed[4:]
	lines := strings.Split(rest, "\n")
	endIdx := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx == -1 {
		return meta, content
	}
	for _, line := range lines[:endIdx] {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		colon := strings.IndexByte(line, ':')
		if colon <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:colon])
		val := strings.TrimSpace(line[colon+1:])
		val = unquoteFrontmatterValue(val)
		if key != "" && val != "" {
			meta[key] = val
		}
	}
	body := strings.Join(lines[endIdx+1:], "\n")
	return meta, body
}

func unquoteFrontmatterValue(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			inner := v[1 : len(v)-1]
			if v[0] == '"' {
				inner = strings.ReplaceAll(inner, `\"`, `"`)
				inner = strings.ReplaceAll(inner, `\\`, `\`)
			}
			return strings.TrimSpace(inner)
		}
	}
	return v
}

func parseImportBool(v string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "yes", "1":
		return true, true
	case "false", "no", "0":
		return false, true
	default:
		return false, false
	}
}

func normalizeImportLocale(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if ValidBlogLocale(trimmed) {
		return trimmed
	}
	lower := strings.ToLower(strings.ReplaceAll(trimmed, "_", "-"))
	switch lower {
	case "zh-cn", "zh-hans":
		return "zh"
	case "zh-tw", "zh-hk", "zh-hant":
		return "zh-TW"
	case "pt", "pt-br":
		return "pt-BR"
	default:
		if ValidBlogLocale(lower) {
			return lower
		}
		return trimmed
	}
}

func extractFirstMarkdownHeading(md string) string {
	inFence := false
	for _, line := range strings.Split(md, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(t, "# ") {
			return truncateRunes(strings.TrimSpace(strings.TrimPrefix(t, "# ")), 160)
		}
	}
	return ""
}

func extractFirstMarkdownParagraph(md string, maxRunes int) string {
	inFence := false
	var parts []string
	for _, line := range strings.Split(md, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if t == "" {
			if len(parts) > 0 {
				break
			}
			continue
		}
		if strings.HasPrefix(t, "#") || strings.HasPrefix(t, ">") || strings.HasPrefix(t, "|") ||
			strings.HasPrefix(t, "---") || strings.HasPrefix(t, "***") || strings.HasPrefix(t, "- ") ||
			strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "![") {
			if len(parts) > 0 {
				break
			}
			continue
		}
		parts = append(parts, stripInlineMarkdown(t))
	}
	return truncateRunes(strings.Join(parts, " "), maxRunes)
}

func stripInlineMarkdown(s string) string {
	// Collapse [text](url) -> text and strip *, _, `
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '[' {
			closeBracket := strings.IndexByte(s[i+1:], ']')
			if closeBracket >= 0 {
				after := i + 1 + closeBracket + 1
				if after < len(s) && s[after] == '(' {
					closeParen := strings.IndexByte(s[after+1:], ')')
					if closeParen >= 0 {
						_, _ = out.WriteString(s[i+1 : i+1+closeBracket])
						i = after + 1 + closeParen + 1
						continue
					}
				}
			}
		}
		if s[i] == '*' || s[i] == '`' {
			i++
			continue
		}
		_ = out.WriteByte(s[i])
		i++
	}
	return strings.Join(strings.Fields(out.String()), " ")
}

func slugifyBlogImport(raw string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(raw) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			_, _ = b.WriteRune(r)
			lastDash = false
		} else if !lastDash && (unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' || r == '.') {
			_ = b.WriteByte('-')
			lastDash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > 96 {
		slug = strings.TrimRight(slug[:96], "-")
	}
	if !ValidBlogSlug(slug) {
		return ""
	}
	return slug
}

func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return strings.TrimSpace(string(runes[:max]))
}
