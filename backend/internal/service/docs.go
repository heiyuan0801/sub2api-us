package service

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

const MaxDocMarkdownBytes = 256 << 10

var (
	ErrDocNotFound         = infraerrors.NotFound("DOC_NOT_FOUND", "Document not found")
	ErrDocConflict         = infraerrors.Conflict("DOC_CONFLICT", "The name or URL is in use, or the document changed. Reload and try again.")
	ErrDocCategoryNotEmpty = infraerrors.Conflict("DOC_CATEGORY_NOT_EMPTY", "Move the articles out of this category before deleting it")
	ErrDocInvalid          = infraerrors.BadRequest("DOC_INVALID", "Check the documentation fields")
	docSlugPattern         = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

var docsMarkdownParser = goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser()

type DocCategory struct {
	ID       int64             `json:"id"`
	Name     string            `json:"name"`
	NameI18n map[string]string `json:"name_i18n,omitempty"`
}

type DocSummary struct {
	ID               int64    `json:"id"`
	CategoryID       int64    `json:"category_id"`
	Slug             string   `json:"slug"`
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	Visibility       string   `json:"visibility"`
	Locale           string   `json:"locale,omitempty"`
	AvailableLocales []string `json:"available_locales,omitempty"`
}

type DocInput struct {
	CategoryID     int64  `json:"category_id"`
	Slug           string `json:"slug"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Visibility     string `json:"visibility"`
	Locale         string `json:"locale,omitempty"`
	Markdown       string `json:"markdown"`
	SEOTitle       string `json:"seo_title"`
	SEODescription string `json:"seo_description"`
	Revision       int64  `json:"revision"`
}

type DocArticle struct {
	ID int64 `json:"id"`
	DocInput
	Status            string    `json:"status"`
	PublishedRevision int64     `json:"published_revision"`
	PublishedSlug     string    `json:"published_slug"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type DocAdminSummary struct {
	DocSummary
	Status            string `json:"status"`
	Revision          int64  `json:"revision"`
	PublishedRevision int64  `json:"published_revision"`
	PublishedSlug     string `json:"published_slug"`
}

type DocPublication struct {
	DocSummary
	OriginalLocale string    `json:"original_locale,omitempty"`
	Markdown       string    `json:"markdown"`
	SEOTitle       string    `json:"seo_title"`
	SEODescription string    `json:"seo_description"`
	PublishedAt    time.Time `json:"published_at"`
}

type DocNavigation struct {
	Categories []DocCategory `json:"categories"`
	Articles   []DocSummary  `json:"articles"`
}

type DocAdminNavigation struct {
	Categories []DocCategory     `json:"categories"`
	Articles   []DocAdminSummary `json:"articles"`
}

type DocSearchResult struct {
	DocSummary
	Snippet string `json:"snippet"`
}

type DocSlugEntry struct {
	Slug              string    `json:"slug"`
	UpdatedAt         time.Time `json:"updated_at"`
	Locale            string    `json:"locale,omitempty"`
	TranslatedLocales []string  `json:"translated_locales,omitempty"`
}

type DocsRepository interface {
	DocTranslationRepository
	Navigation(context.Context, bool, string) (*DocNavigation, error)
	Publication(context.Context, string, bool, string) (*DocPublication, error)
	PublicMetadata(context.Context, string) (string, string, error)
	PublicSlugs(context.Context) ([]DocSlugEntry, error)
	Search(context.Context, string, bool, string) ([]DocSearchResult, error)
	AdminNavigation(context.Context) (*DocAdminNavigation, error)
	Article(context.Context, int64) (*DocArticle, error)
	SaveArticle(context.Context, int64, DocInput) (*DocArticle, error)
	Publish(context.Context, int64, int64, []uuid.UUID) (*DocArticle, error)
	Offline(context.Context, int64, int64) (*DocArticle, error)
	DeleteArticle(context.Context, int64, int64) ([]string, error)
	SaveCategory(context.Context, int64, string, map[string]string) (*DocCategory, error)
	DeleteCategory(context.Context, int64) error
	SortCategories(context.Context, []int64) error
	SortArticles(context.Context, int64, []int64) error
	SaveImage(context.Context, int64, DocImage) error
	AdminImage(context.Context, int64, uuid.UUID) (*DocImage, error)
	PublishedImage(context.Context, uuid.UUID, bool) (*DocImage, error)
}

type DocsService struct {
	repo       DocsRepository
	images     *ImageStorageSettingService
	encryptor  SecretEncryptor
	translator *GroupTranslationService
}

func NewDocsService(repo DocsRepository, images *ImageStorageSettingService, encryptor SecretEncryptor) *DocsService {
	return &DocsService{repo: repo, images: images, encryptor: encryptor}
}

func ProvideDocsService(repo DocsRepository, images *ImageStorageSettingService, encryptor SecretEncryptor, translator *GroupTranslationService) *DocsService {
	svc := NewDocsService(repo, images, encryptor)
	svc.translator = translator
	return svc
}

func (s *DocsService) SetTranslator(translator *GroupTranslationService) {
	s.translator = translator
}

func ValidDocSlug(slug string) bool {
	return slug != "batch-image" && len(slug) <= 96 && docSlugPattern.MatchString(slug)
}

func (s *DocsService) Navigation(ctx context.Context, signedIn bool, locale string) (*DocNavigation, error) {
	return s.repo.Navigation(ctx, signedIn, locale)
}

func (s *DocsService) Publication(ctx context.Context, slug string, signedIn bool, locale string) (*DocPublication, error) {
	if !ValidDocSlug(slug) {
		return nil, ErrDocNotFound
	}
	return s.repo.Publication(ctx, slug, signedIn, locale)
}

func (s *DocsService) PublicMetadata(ctx context.Context, slug string) (string, string, error) {
	if !ValidDocSlug(slug) {
		return "", "", ErrDocNotFound
	}
	return s.repo.PublicMetadata(ctx, slug)
}

func (s *DocsService) PublicSlugs(ctx context.Context) ([]DocSlugEntry, error) {
	return s.repo.PublicSlugs(ctx)
}

func (s *DocsService) Search(ctx context.Context, query string, signedIn bool, locale string) ([]DocSearchResult, error) {
	query = strings.Join(strings.Fields(query), " ")
	if utf8.RuneCountInString(query) > 120 || strings.IndexByte(query, 0) >= 0 {
		return nil, ErrDocInvalid
	}
	if query == "" {
		return []DocSearchResult{}, nil
	}
	return s.repo.Search(ctx, query, signedIn, locale)
}

func (s *DocsService) AdminNavigation(ctx context.Context) (*DocAdminNavigation, error) {
	return s.repo.AdminNavigation(ctx)
}

func (s *DocsService) Article(ctx context.Context, id int64) (*DocArticle, error) {
	return s.repo.Article(ctx, id)
}

func (s *DocsService) SaveArticle(ctx context.Context, id int64, in DocInput) (*DocArticle, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	in.Description = strings.TrimSpace(in.Description)
	in.SEOTitle = strings.TrimSpace(in.SEOTitle)
	in.SEODescription = strings.TrimSpace(in.SEODescription)
	in.Locale = strings.TrimSpace(in.Locale)
	if in.Locale != "" && !ValidDocLocale(in.Locale) {
		return nil, ErrDocInvalid
	}
	if id == 0 && in.Locale == "" {
		in.Locale = InferDocLocale(in.Title, in.Markdown)
	}
	if in.CategoryID < 1 || (id != 0 && in.Revision < 1) || !ValidDocSlug(in.Slug) ||
		in.Title == "" || len(in.Markdown) > MaxDocMarkdownBytes ||
		(in.Visibility != "public" && in.Visibility != "authenticated") {
		return nil, ErrDocInvalid
	}
	for _, field := range []struct {
		value string
		max   int
	}{
		{in.Title, 160}, {in.Description, 320}, {in.SEOTitle, 160}, {in.SEODescription, 320}, {in.Markdown, MaxDocMarkdownBytes},
	} {
		if strings.IndexByte(field.value, 0) >= 0 || !utf8.ValidString(field.value) || utf8.RuneCountInString(field.value) > field.max {
			return nil, ErrDocInvalid
		}
	}
	return s.repo.SaveArticle(ctx, id, in)
}

func (s *DocsService) Publish(ctx context.Context, id, revision int64) (*DocArticle, error) {
	article, err := s.repo.Article(ctx, id)
	if err != nil {
		return nil, err
	}
	if revision < 1 || article.Revision != revision {
		return nil, ErrDocConflict
	}
	if strings.TrimSpace(article.Markdown) == "" {
		return nil, ErrDocInvalid
	}
	images, err := docImageIDs(article.Markdown)
	if err != nil {
		return nil, err
	}
	return s.repo.Publish(ctx, id, revision, images)
}

func DocImageReferences(markdown string) ([]uuid.UUID, error) {
	return docImageIDs(markdown)
}

func docImageIDs(markdown string) ([]uuid.UUID, error) {
	return markdownImageIDs(markdown, "/api/v1/docs/images/", ErrDocInvalid)
}

// Only actual Markdown image nodes grant public image access, including reference-style images.
func markdownImageIDs(markdown, prefix string, invalid error) ([]uuid.UUID, error) {
	seen := make(map[uuid.UUID]bool)
	images := make([]uuid.UUID, 0)
	tree := docsMarkdownParser.Parse(text.NewReader([]byte(markdown)))
	err := ast.Walk(tree, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		image, ok := node.(*ast.Image)
		if !entering || !ok || !strings.HasPrefix(string(image.Destination), prefix) {
			return ast.WalkContinue, nil
		}
		rawID := string(image.Destination[len(prefix):])
		id, err := uuid.Parse(rawID)
		if err != nil || len(rawID) != 36 {
			return ast.WalkStop, invalid
		}
		if !seen[id] {
			seen[id] = true
			images = append(images, id)
		}
		return ast.WalkContinue, nil
	})
	return images, err
}

func (s *DocsService) Offline(ctx context.Context, id, revision int64) (*DocArticle, error) {
	return s.repo.Offline(ctx, id, revision)
}

func (s *DocsService) SaveCategory(ctx context.Context, id int64, name string, nameI18n map[string]string) (*DocCategory, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.IndexByte(name, 0) >= 0 || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 100 {
		return nil, ErrDocInvalid
	}
	normalized, err := NormalizeDocCategoryNameI18n(nameI18n)
	if err != nil {
		return nil, err
	}
	return s.repo.SaveCategory(ctx, id, name, normalized)
}

func (s *DocsService) DocTranslations(ctx context.Context, id int64) ([]DocTranslation, error) {
	if id <= 0 {
		return nil, ErrDocNotFound
	}
	return s.repo.DocTranslations(ctx, id)
}

func (s *DocsService) EnqueueDocTranslations(ctx context.Context, id, revision int64, locales []string) ([]DocTranslation, error) {
	if id <= 0 {
		return nil, ErrDocNotFound
	}
	if revision < 1 {
		return nil, ErrDocInvalid
	}
	return s.repo.EnqueueDocTranslations(ctx, id, revision, locales)
}

type DocCategoryBatchTranslateResult struct {
	Total      int           `json:"total"`
	Translated int           `json:"translated"`
	Skipped    int           `json:"skipped"`
	Failed     int           `json:"failed"`
	Categories []DocCategory `json:"categories"`
}

func (s *DocsService) TranslateCategoryName(ctx context.Context, name string, locales []string) (map[string]string, error) {
	if s.translator == nil {
		return nil, infraerrors.New(http.StatusServiceUnavailable, "DOC_TRANSLATION_UNAVAILABLE", "Documentation translation is unavailable")
	}
	return s.translator.TranslateCategoryName(ctx, name, locales)
}

func (s *DocsService) TranslateCategoriesBatch(ctx context.Context, categoryID int64, locales []string, overwrite bool) (*DocCategoryBatchTranslateResult, error) {
	if s.translator == nil {
		return nil, infraerrors.New(http.StatusServiceUnavailable, "DOC_TRANSLATION_UNAVAILABLE", "Documentation translation is unavailable")
	}
	targetLocales := locales
	if len(targetLocales) == 0 {
		targetLocales = DefaultTranslationLocales()
	} else {
		var err error
		targetLocales, err = normalizeTranslationTargetLocales(targetLocales)
		if err != nil {
			return nil, err
		}
	}

	nav, err := s.repo.AdminNavigation(ctx)
	if err != nil {
		return nil, err
	}
	targets := nav.Categories
	if categoryID > 0 {
		var matched []DocCategory
		for _, cat := range nav.Categories {
			if cat.ID == categoryID {
				matched = append(matched, cat)
				break
			}
		}
		if len(matched) == 0 {
			return nil, ErrDocNotFound
		}
		targets = matched
	}

	type categoryOutcome struct {
		category DocCategory
		status   uint8
	}
	const (
		outcomeSkipped    uint8 = 0
		outcomeTranslated uint8 = 1
		outcomeFailed     uint8 = 2
	)
	outcomes := make([]categoryOutcome, len(targets))
	var saveMu sync.Mutex

	processCategory := func(cat DocCategory) categoryOutcome {
		if ctx.Err() != nil {
			return categoryOutcome{category: cat, status: outcomeFailed}
		}

		existing := make(map[string]string, len(cat.NameI18n))
		for k, v := range cat.NameI18n {
			if strings.TrimSpace(v) != "" {
				existing[domain.CanonicalLocale(k)] = strings.TrimSpace(v)
			}
		}

		missing := make([]string, 0, len(targetLocales))
		for _, loc := range targetLocales {
			if overwrite || strings.TrimSpace(existing[loc]) == "" {
				missing = append(missing, loc)
			}
		}
		if len(missing) == 0 {
			return categoryOutcome{category: cat, status: outcomeSkipped}
		}

		translated, err := s.translator.TranslateCategoryName(ctx, cat.Name, missing)
		if err != nil {
			return categoryOutcome{category: cat, status: outcomeFailed}
		}

		merged := make(map[string]string, len(existing)+len(translated))
		for k, v := range existing {
			merged[k] = v
		}
		for k, v := range translated {
			canon := domain.CanonicalLocale(k)
			if overwrite || strings.TrimSpace(merged[canon]) == "" {
				merged[canon] = strings.TrimSpace(v)
			}
		}

		saveMu.Lock()
		saved, err := s.repo.SaveCategory(ctx, cat.ID, cat.Name, merged)
		saveMu.Unlock()
		if err != nil {
			return categoryOutcome{category: cat, status: outcomeFailed}
		}
		return categoryOutcome{category: *saved, status: outcomeTranslated}
	}

	if len(targets) <= 1 {
		for i, cat := range targets {
			outcomes[i] = processCategory(cat)
		}
	} else {
		const maxCategoryTranslateWorkers = 3
		workers := maxCategoryTranslateWorkers
		if len(targets) < workers {
			workers = len(targets)
		}
		jobs := make(chan int, len(targets))
		for i := range targets {
			jobs <- i
		}
		close(jobs)

		var wg sync.WaitGroup
		wg.Add(workers)
		for range workers {
			go func() {
				defer wg.Done()
				for idx := range jobs {
					outcomes[idx] = processCategory(targets[idx])
				}
			}()
		}
		wg.Wait()
	}

	result := &DocCategoryBatchTranslateResult{
		Total:      len(targets),
		Categories: make([]DocCategory, 0, len(targets)),
	}
	for _, out := range outcomes {
		result.Categories = append(result.Categories, out.category)
		switch out.status {
		case outcomeTranslated:
			result.Translated++
		case outcomeSkipped:
			result.Skipped++
		case outcomeFailed:
			result.Failed++
		}
	}

	return result, nil
}

func (s *DocsService) DeleteCategory(ctx context.Context, id int64) error {
	return s.repo.DeleteCategory(ctx, id)
}

func (s *DocsService) SortCategories(ctx context.Context, ids []int64) error {
	return s.repo.SortCategories(ctx, ids)
}

func (s *DocsService) SortArticles(ctx context.Context, category int64, ids []int64) error {
	return s.repo.SortArticles(ctx, category, ids)
}

const DocPlaceholderDomain = "your-sub2api.example"

// NormalizeDocBaseURL validates and normalizes an http/https site base URL
// (trimming whitespace and trailing slashes). Invalid values return "".
func NormalizeDocBaseURL(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" || strings.ContainsRune(value, '\\') || strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return ""
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return ""
	}
	return strings.TrimRight(u.String(), "/")
}

// ResolveDocBaseURL picks api_base_url first, then frontend_url, returning "" if both are empty/invalid.
func ResolveDocBaseURL(apiBaseURL, frontendURL string) string {
	if u := NormalizeDocBaseURL(apiBaseURL); u != "" {
		return u
	}
	return NormalizeDocBaseURL(frontendURL)
}

// ReplaceDocPlaceholderDomain dynamically replaces https://your-sub2api.example,
// http://your-sub2api.example, and bare your-sub2api.example with the configured
// site base URL while preserving API key placeholders (e.g. YOUR_API_KEY).
// When rawBaseURL is empty or invalid, content is returned unchanged.
func ReplaceDocPlaceholderDomain(content, rawBaseURL string) string {
	if !strings.Contains(content, DocPlaceholderDomain) {
		return content
	}
	fullBase := NormalizeDocBaseURL(rawBaseURL)
	if fullBase == "" {
		return content
	}
	bareBase := strings.TrimPrefix(strings.TrimPrefix(fullBase, "https://"), "http://")
	replacer := strings.NewReplacer(
		"https://"+DocPlaceholderDomain, fullBase,
		"http://"+DocPlaceholderDomain, fullBase,
		DocPlaceholderDomain, bareBase,
	)
	return replacer.Replace(content)
}

// ApplyDocPlaceholderDomainToPublication replaces placeholder domains in public doc fields.
func ApplyDocPlaceholderDomainToPublication(pub *DocPublication, baseURL string) *DocPublication {
	if pub == nil || baseURL == "" {
		return pub
	}
	clone := *pub
	clone.Title = ReplaceDocPlaceholderDomain(clone.Title, baseURL)
	clone.Description = ReplaceDocPlaceholderDomain(clone.Description, baseURL)
	clone.Markdown = ReplaceDocPlaceholderDomain(clone.Markdown, baseURL)
	clone.SEOTitle = ReplaceDocPlaceholderDomain(clone.SEOTitle, baseURL)
	clone.SEODescription = ReplaceDocPlaceholderDomain(clone.SEODescription, baseURL)
	return &clone
}

// ApplyDocPlaceholderDomainToNavigation replaces placeholder domains in public navigation summaries.
func ApplyDocPlaceholderDomainToNavigation(nav *DocNavigation, baseURL string) *DocNavigation {
	if nav == nil || baseURL == "" {
		return nav
	}
	articles := make([]DocSummary, len(nav.Articles))
	for i, a := range nav.Articles {
		a.Title = ReplaceDocPlaceholderDomain(a.Title, baseURL)
		a.Description = ReplaceDocPlaceholderDomain(a.Description, baseURL)
		articles[i] = a
	}
	return &DocNavigation{
		Categories: nav.Categories,
		Articles:   articles,
	}
}

// ApplyDocPlaceholderDomainToSearchResults replaces placeholder domains in public search results.
func ApplyDocPlaceholderDomainToSearchResults(results []DocSearchResult, baseURL string) []DocSearchResult {
	if len(results) == 0 || baseURL == "" {
		return results
	}
	out := make([]DocSearchResult, len(results))
	for i, r := range results {
		r.Title = ReplaceDocPlaceholderDomain(r.Title, baseURL)
		r.Description = ReplaceDocPlaceholderDomain(r.Description, baseURL)
		r.Snippet = ReplaceDocPlaceholderDomain(r.Snippet, baseURL)
		out[i] = r
	}
	return out
}
