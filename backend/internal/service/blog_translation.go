package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/google/uuid"
)

var blogLocales = []struct{ code, name string }{
	{"zh", "Simplified Chinese"}, {"en", "English"}, {"zh-TW", "Traditional Chinese (Taiwan)"},
	{"ja", "Japanese"}, {"ko", "Korean"}, {"es", "Spanish"}, {"fr", "French"},
	{"de", "German"}, {"pt-BR", "Brazilian Portuguese"},
}

func blogLocaleName(code string) string {
	for _, locale := range blogLocales {
		if locale.code == code {
			return locale.name
		}
	}
	return ""
}

func ValidBlogLocale(code string) bool { return blogLocaleName(code) != "" }

func BlogTargetLocales(source string, requested []string) ([]string, error) {
	if !ValidBlogLocale(source) || len(requested) >= len(blogLocales) {
		return nil, ErrBlogInvalid
	}
	for _, code := range requested {
		if code == source || !ValidBlogLocale(code) {
			return nil, ErrBlogInvalid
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

// Cover images and publication status do not change the text sent to the provider.
func BlogSourceHash(fields BlogFields, locale, markdown string) string {
	hash := sha256.Sum256([]byte(strings.Join([]string{fields.Slug, fields.Title, fields.Description, locale, markdown}, "\x00")))
	return hex.EncodeToString(hash[:])
}

func (post BlogPost) TranslationSourceHash() string {
	return BlogSourceHash(post.BlogFields, post.Locale, post.Markdown)
}

type BlogTranslation struct {
	Locale        string `json:"locale"`
	State         string `json:"state"`
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	PublishedSlug string `json:"published_slug"`
	CurrentIsLive bool   `json:"current_is_live"`
	LastError     string `json:"last_error"`
}

type BlogTranslationJob struct {
	PostID     int64
	Locale     string
	SourceHash string
	Token      uuid.UUID
	Attempts   int
}

type BlogTranslationOutput struct {
	BlogFields
	Markdown string
}

type BlogTranslationRepository interface {
	EnqueueBlogTranslations(context.Context, int64, int64, []string) ([]BlogTranslation, error)
	BlogTranslations(context.Context, int64) ([]BlogTranslation, error)
	ClaimBlogTranslation(context.Context) (*BlogTranslationJob, error)
	RenewBlogTranslation(context.Context, BlogTranslationJob) (bool, error)
	FinishBlogTranslation(context.Context, BlogTranslationJob, *BlogTranslationOutput, string) error
}

const BlogTranslationMaxAttempts = 3

type BlogTranslationWorker struct {
	posts      BlogRepository
	translator *GroupTranslationService
	chat       translationChat
	cancel     context.CancelFunc
	done       chan struct{}
}

func ProvideBlogTranslationWorker(posts BlogRepository, translator *GroupTranslationService, cfg *config.Config) *BlogTranslationWorker {
	worker := &BlogTranslationWorker{
		posts:      posts,
		translator: translator,
		chat:       defaultTranslationChat(nil),
	}
	if cfg != nil && cfg.RunsBackgroundJobs() {
		worker.start()
	}
	return worker
}

func (w *BlogTranslationWorker) resolveChat(ctx context.Context) (translationChat, error) {
	if w.translator != nil {
		return w.translator.ResolveChat(ctx)
	}
	return w.chat, nil
}

func (w *BlogTranslationWorker) start() {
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
				slog.Warn("Blog translation queue unavailable", "error", err)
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

func (w *BlogTranslationWorker) Stop() {
	if w == nil || w.cancel == nil {
		return
	}
	w.cancel()
	<-w.done
	w.chat.client.CloseIdleConnections()
}

func (w *BlogTranslationWorker) translateNext(ctx context.Context) (bool, error) {
	job, err := w.posts.ClaimBlogTranslation(ctx)
	if job == nil || err != nil {
		return false, err
	}

	post, err := w.posts.Post(ctx, job.PostID)
	if errors.Is(err, ErrBlogNotFound) {
		return true, nil
	}
	if err != nil {
		return true, err
	}
	var output *BlogTranslationOutput
	var failure string
	switch {
	case post.TranslationSourceHash() != job.SourceHash:
		failure = "source_changed"
	case job.Attempts > BlogTranslationMaxAttempts:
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
			output, err = translateBlogPost(ctx, *post, job.Locale, func(ctx context.Context, prompt string) (string, error) {
				active, err := w.posts.RenewBlogTranslation(ctx, *job)
				if err != nil {
					return "", err
				}
				if !active {
					return "", errBlogTranslationReplaced
				}
				return chat.complete(ctx, prompt, maxTokens)
			})
		}
		switch {
		case errors.Is(err, errBlogTranslationReplaced):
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
			slog.Warn("Blog translation attempt failed", "post_id", job.PostID, "locale", job.Locale, "attempt", job.Attempts, "failure", failure, "error", err)
		}
	}

	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return true, w.posts.FinishBlogTranslation(saveCtx, *job, output, failure)
}

var errBlogTranslationReplaced = errors.New("blog translation replaced")
