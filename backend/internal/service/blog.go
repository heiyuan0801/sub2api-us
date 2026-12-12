package service

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/google/uuid"
)

var (
	ErrBlogNotFound = infraerrors.NotFound("BLOG_NOT_FOUND", "Blog post not found")
	ErrBlogConflict = infraerrors.Conflict("BLOG_CONFLICT", "The URL is in use, or this post has changed. Reload and try again.")
	ErrBlogInvalid  = infraerrors.BadRequest("BLOG_INVALID", "Check the blog post fields")
)

type BlogFields struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type BlogInput struct {
	BlogFields
	CoverImage *string `json:"cover_image,omitempty"`
	Locale     *string `json:"locale,omitempty"`
	Markdown   string  `json:"markdown"`
	Revision   int64   `json:"revision"`
}

type BlogSummary struct {
	CoverImage string `json:"cover_image"`
	ID         int64  `json:"id"`
	Locale     string `json:"locale,omitempty"`
	BlogFields
	PublishedAt time.Time `json:"published_at"`
}

type BlogPublication struct {
	BlogSummary
	UpdatedAt      time.Time          `json:"updated_at,omitempty"`
	Markdown       string             `json:"markdown"`
	OriginalSlug   string             `json:"original_slug"`
	OriginalLocale string             `json:"original_locale,omitempty"`
	Translations   []BlogLanguageLink `json:"translations"`
}

type BlogSitemapEntry struct {
	Slug           string
	UpdatedAt      time.Time
	OriginalSlug   string
	OriginalLocale string
	Translations   []BlogLanguageLink
}

type BlogLanguageLink struct {
	Locale string `json:"locale"`
	Slug   string `json:"slug"`
}

type BlogAdminSummary struct {
	CoverImage string `json:"cover_image"`
	ID         int64  `json:"id"`
	BlogFields
	Locale            string    `json:"locale,omitempty"`
	Revision          int64     `json:"revision"`
	Status            string    `json:"status"`
	PublishedRevision int64     `json:"published_revision"`
	PublishedSlug     string    `json:"published_slug"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type BlogPost struct {
	BlogAdminSummary
	Markdown string `json:"markdown"`
}

type BlogRepository interface {
	BlogTranslationRepository
	PublicPosts(context.Context, pagination.PaginationParams, string) ([]BlogSummary, int64, error)
	Publication(context.Context, string) (*BlogPublication, error)
	PublicMetadata(context.Context, string) (*BlogPublication, error)
	PublicSlugs(context.Context) ([]string, error)
	PublicSitemapEntries(context.Context) ([]BlogSitemapEntry, error)
	AdminPosts(context.Context, pagination.PaginationParams) ([]BlogAdminSummary, int64, error)
	Post(context.Context, int64) (*BlogPost, error)
	PostBySlug(context.Context, string) (*BlogPost, error)
	SavePost(context.Context, int64, BlogInput) (*BlogPost, error)
	SetPublished(context.Context, int64, int64, bool) (*BlogPost, error)
	DeletePost(context.Context, int64, int64) error
	UploadImage(context.Context, int64, []byte) (string, error)
	AdminImage(context.Context, int64, uuid.UUID) (*BlogImage, error)
	PublishedImage(context.Context, uuid.UUID) (*BlogImage, error)
}

func ValidBlogSlug(slug string) bool {
	return len(slug) <= 96 && docSlugPattern.MatchString(slug)
}

var blogPublicSlugPattern = regexp.MustCompile(`^[\p{L}\p{N}]+(?:-[\p{L}\p{N}]+)*$`)

func ValidPublicBlogSlug(slug string) bool {
	return utf8.RuneCountInString(slug) <= 96 && blogPublicSlugPattern.MatchString(slug)
}

func (in BlogInput) Normalize(id int64) (BlogInput, error) {
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	if in.Locale != nil && *in.Locale != "" && !ValidBlogLocale(*in.Locale) {
		return in, ErrBlogInvalid
	}
	if !ValidBlogSlug(in.Slug) || in.Title == "" || utf8.RuneCountInString(in.Title) > 160 ||
		utf8.RuneCountInString(in.Description) > 320 || len(in.Markdown) > MaxDocMarkdownBytes ||
		(id == 0 && in.Revision != 0) || (id != 0 && in.Revision < 1) {
		return in, ErrBlogInvalid
	}
	for _, s := range []string{in.Title, in.Description, in.Markdown} {
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
			return in, ErrBlogInvalid
		}
	}
	return in, nil
}
