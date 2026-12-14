package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/google/uuid"
)

const DocTranslationMaxAttempts = 3

var errDocTranslationReplaced = errors.New("doc translation replaced")

func ValidDocLocale(code string) bool {
	return ValidBlogLocale(code)
}

// InferDocLocale detects the source language of a documentation article when
// no explicit locale is stored: "zh" if Han runes appear in title or markdown, else "en".
func InferDocLocale(title, markdown string) string {
	for _, sample := range []string{title, markdown} {
		for _, r := range sample {
			if unicode.Is(unicode.Han, r) {
				return "zh"
			}
		}
	}
	return "en"
}

// EffectiveDocLocale returns locale if it is one of the 9 supported site locales,
// otherwise infers the locale from title/markdown.
func EffectiveDocLocale(locale, title, markdown string) string {
	trimmed := strings.TrimSpace(locale)
	if ValidDocLocale(trimmed) {
		return trimmed
	}
	return InferDocLocale(title, markdown)
}

// DocTargetLocales validates and expands requested target locales for translating
// a doc article from source. When requested is empty, all other 8 site locales are returned.
func DocTargetLocales(source string, requested []string) ([]string, error) {
	if !ValidDocLocale(source) || len(requested) >= len(blogLocales) {
		return nil, ErrDocInvalid
	}
	for _, code := range requested {
		if code == source || !ValidDocLocale(code) {
			return nil, ErrDocInvalid
		}
	}
	targets := make([]string, 0, len(blogLocales)-1)
	for _, locale := range blogLocales {
		if locale.code == source {
			continue
		}
		if len(requested) == 0 {
			targets = append(targets, locale.code)
			continue
		}
		for _, code := range requested {
			if code == locale.code {
				targets = append(targets, code)
				break
			}
		}
	}
	return targets, nil
}

// DocSourceHash computes a deterministic hash over all translatable text fields
// and the effective source locale of a documentation article.
func DocSourceHash(title, description, seoTitle, seoDescription, locale, markdown string) string {
	effective := EffectiveDocLocale(locale, title, markdown)
	hash := sha256.Sum256([]byte(strings.Join([]string{title, description, seoTitle, seoDescription, effective, markdown}, "\x00")))
	return hex.EncodeToString(hash[:])
}

func (article DocArticle) TranslationSourceHash() string {
	return DocSourceHash(article.Title, article.Description, article.SEOTitle, article.SEODescription, article.Locale, article.Markdown)
}

// NormalizeDocCategoryNameI18n validates and canonicalizes a category's name_i18n map.
func NormalizeDocCategoryNameI18n(in map[string]string) (map[string]string, error) {
	if len(in) == 0 {
		return nil, nil
	}
	if len(in) > groupTranslationMaxLocales {
		return nil, ErrDocInvalid
	}
	out := make(map[string]string, len(in))
	for rawLocale, rawName := range in {
		rawLocale = strings.TrimSpace(rawLocale)
		if rawLocale == "" || len(rawLocale) > 35 || !groupI18nLocalePattern.MatchString(rawLocale) {
			return nil, ErrDocInvalid
		}
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		if strings.IndexByte(name, 0) >= 0 || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 100 {
			return nil, ErrDocInvalid
		}
		out[domain.CanonicalLocale(rawLocale)] = name
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// LocalizeDocCategoryName resolves a category's localized name for the requested
// locale code, falling back to primary language match, then default name.
func LocalizeDocCategoryName(defaultName string, i18n map[string]string, locale string) string {
	locale = strings.TrimSpace(locale)
	if locale == "" || len(i18n) == 0 {
		return defaultName
	}
	primary, _, _ := strings.Cut(locale, "-")
	for _, candidate := range []string{locale, primary} {
		if candidate == "" {
			continue
		}
		canon := domain.CanonicalLocale(candidate)
		if val := strings.TrimSpace(i18n[canon]); val != "" {
			return val
		}
		matchedKey := ""
		for k, v := range i18n {
			if strings.EqualFold(k, canon) && strings.TrimSpace(v) != "" && (matchedKey == "" || k < matchedKey) {
				matchedKey = k
			}
		}
		if matchedKey != "" {
			return strings.TrimSpace(i18n[matchedKey])
		}
	}
	return defaultName
}

// matchSupportedDocLocale maps a BCP 47 tag (such as "zh-CN", "zh-Hans", "zh-Hant",
// "pt", "ja-JP") to one of the 9 canonical site locales, or "" if unsupported.
func matchSupportedDocLocale(raw string) string {
	tag := strings.ReplaceAll(strings.TrimSpace(raw), "_", "-")
	if tag == "" || tag == "*" {
		return ""
	}
	canon := domain.CanonicalLocale(tag)
	if ValidDocLocale(canon) {
		return canon
	}
	lower := strings.ToLower(canon)
	switch {
	case lower == "zh-tw" || lower == "zh-hk" || lower == "zh-mo" || strings.HasPrefix(lower, "zh-hant"):
		return "zh-TW"
	case lower == "zh-cn" || lower == "zh-sg" || strings.HasPrefix(lower, "zh-hans") || lower == "zh":
		return "zh"
	case lower == "pt" || strings.HasPrefix(lower, "pt-"):
		return "pt-BR"
	}
	primary, _, _ := strings.Cut(lower, "-")
	if ValidDocLocale(primary) {
		return primary
	}
	return ""
}

// ResolveDocRequestLocale resolves the requested public documentation locale from
// ?lang=<code> first, falling back to Accept-Language header, then "" (original locale).
func ResolveDocRequestLocale(queryLang, acceptLanguage string) string {
	if trimmed := strings.TrimSpace(queryLang); trimmed != "" {
		return matchSupportedDocLocale(trimmed)
	}
	if strings.TrimSpace(acceptLanguage) == "" {
		return ""
	}
	type weightedTag struct {
		locale string
		q      float64
		order  int
	}
	var best weightedTag
	for i, part := range strings.Split(acceptLanguage, ",") {
		tag, params, _ := strings.Cut(part, ";")
		q := 1.0
		if value, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err != nil || parsed <= 0 {
				continue
			}
			q = parsed
		}
		loc := matchSupportedDocLocale(tag)
		if loc == "" {
			continue
		}
		if best.locale == "" || q > best.q {
			best = weightedTag{locale: loc, q: q, order: i}
		}
	}
	return best.locale
}

type DocTranslation struct {
	Locale        string `json:"locale"`
	State         string `json:"state"`
	Title         string `json:"title"`
	Published     bool   `json:"published"`
	CurrentIsLive bool   `json:"current_is_live"`
	LastError     string `json:"last_error"`
}

type DocTranslationJob struct {
	ArticleID  int64
	Locale     string
	SourceHash string
	Token      uuid.UUID
	Attempts   int
}

type DocTranslationOutput struct {
	Title          string
	Description    string
	SEOTitle       string
	SEODescription string
	Markdown       string
}

type DocTranslationRepository interface {
	EnqueueDocTranslations(context.Context, int64, int64, []string) ([]DocTranslation, error)
	DocTranslations(context.Context, int64) ([]DocTranslation, error)
	ClaimDocTranslation(context.Context) (*DocTranslationJob, error)
	RenewDocTranslation(context.Context, DocTranslationJob) (bool, error)
	FinishDocTranslation(context.Context, DocTranslationJob, *DocTranslationOutput, string) error
}

type DocCategoryTranslateInput struct {
	CategoryID int64    `json:"category_id"`
	Name       string   `json:"name"`
	Locales    []string `json:"locales"`
	Overwrite  bool     `json:"overwrite"`
}

type DocCategoryTranslateResult struct {
	NameI18n   map[string]string `json:"name_i18n,omitempty"`
	Total      int               `json:"total,omitempty"`
	Translated int               `json:"translated,omitempty"`
	Skipped    int               `json:"skipped,omitempty"`
	Failed     int               `json:"failed,omitempty"`
	Categories []DocCategory     `json:"categories,omitempty"`
}

type DocsTranslationWorker struct {
	docs       DocsRepository
	translator *GroupTranslationService
	chat       translationChat
	cancel     context.CancelFunc
	done       chan struct{}
}

func ProvideDocsTranslationWorker(docs DocsRepository, translator *GroupTranslationService, cfg *config.Config) *DocsTranslationWorker {
	worker := &DocsTranslationWorker{
		docs:       docs,
		translator: translator,
		chat:       defaultTranslationChat(nil),
	}
	if cfg != nil && cfg.RunsBackgroundJobs() {
		worker.start()
	}
	return worker
}

func (w *DocsTranslationWorker) resolveChat(ctx context.Context) (translationChat, error) {
	if w.translator != nil {
		return w.translator.ResolveChat(ctx)
	}
	return w.chat, nil
}

func (w *DocsTranslationWorker) start() {
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.done = make(chan struct{})
	go func() {
		defer close(w.done)
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for ctx.Err() == nil {
			worked, err := w.translateNext(ctx)
			if err != nil && ctx.Err() == nil {
				slog.Warn("Docs translation queue unavailable", "error", err)
			}
			if worked && err == nil {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (w *DocsTranslationWorker) Stop() {
	if w == nil || w.cancel == nil {
		return
	}
	w.cancel()
	<-w.done
	if w.chat.client != nil {
		w.chat.client.CloseIdleConnections()
	}
}

func (w *DocsTranslationWorker) translateNext(ctx context.Context) (bool, error) {
	job, err := w.docs.ClaimDocTranslation(ctx)
	if job == nil || err != nil {
		return false, err
	}

	article, err := w.docs.Article(ctx, job.ArticleID)
	if errors.Is(err, ErrDocNotFound) {
		return true, nil
	}
	if err != nil {
		return true, err
	}

	var output *DocTranslationOutput
	var failure string
	switch {
	case article.TranslationSourceHash() != job.SourceHash:
		failure = "source_changed"
	case job.Attempts > DocTranslationMaxAttempts:
		failure = "unavailable"
	default:
		chat, resolveErr := w.resolveChat(ctx)
		if resolveErr != nil {
			err = resolveErr
		} else {
			maxTokens := 0
			if chat.bilibili {
				maxTokens = 8192
			}
			output, err = translateDocArticle(ctx, *article, job.Locale, func(ctx context.Context, prompt string) (string, error) {
				active, err := w.docs.RenewDocTranslation(ctx, *job)
				if err != nil {
					return "", err
				}
				if !active {
					return "", errDocTranslationReplaced
				}
				return chat.complete(ctx, prompt, maxTokens)
			})
		}
		switch {
		case errors.Is(err, errDocTranslationReplaced):
			return true, nil
		case ctx.Err() != nil:
			failure = "interrupted"
		case errors.Is(err, errTranslationTimeout):
			failure = "timeout"
		case errors.Is(err, errTranslationLimited):
			failure = "rate_limited"
		case errors.Is(err, errTranslationOutput):
			failure = "invalid_output"
		case err != nil:
			failure = "unavailable"
		}
		if failure != "" && failure != "interrupted" {
			slog.Warn("Doc translation attempt failed", "article_id", job.ArticleID, "locale", job.Locale, "attempt", job.Attempts, "failure", failure, "error", err)
		}
	}

	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return true, w.docs.FinishDocTranslation(saveCtx, *job, output, failure)
}
