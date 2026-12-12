package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type blogRepository struct{ db *sql.DB }

func NewBlogRepository(db *sql.DB) service.BlogRepository { return &blogRepository{db: db} }

func blogError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrBlogNotFound
	}
	var pgErr *pq.Error
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return service.ErrBlogConflict
	}
	return err
}

const blogCoverField = "COALESCE('" + service.BlogImagePrefix + "' || cover_image_id::text,'')"
const blogPublicationCoverField = "COALESCE('" + service.BlogImagePrefix + "' || p.cover_image_id::text,'')"
const blogAdminFields = "b.id,b.slug,b.title,b.description,b.revision,b.status,coalesce(p.revision,0),coalesce(p.slug,''),b.updated_at,COALESCE('" + service.BlogImagePrefix + "' || b.cover_image_id::text,''),b.locale"
const blogAdminFrom = " FROM blog_posts b LEFT JOIN blog_publications p ON p.post_id=b.id"

func blogPublicFieldsTo(s *service.BlogSummary) []any {
	return []any{&s.ID, &s.Slug, &s.Title, &s.Description, &s.PublishedAt, &s.CoverImage, &s.Locale}
}

func blogAdminFieldsTo(s *service.BlogAdminSummary) []any {
	return []any{&s.ID, &s.Slug, &s.Title, &s.Description, &s.Revision, &s.Status, &s.PublishedRevision, &s.PublishedSlug, &s.UpdatedAt, &s.CoverImage, &s.Locale}
}

func blogPage[T any](ctx context.Context, db *sql.DB, page pagination.PaginationParams, countSQL, pageSQL string, fields func(*T) []any, args ...any) ([]T, int64, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var total int64
	if err := tx.QueryRowContext(ctx, countSQL).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := tx.QueryContext(ctx, pageSQL, append([]any{page.Limit(), page.Offset()}, args...)...)
	items, err := collectRows(rows, err, fields)
	if err != nil {
		return nil, 0, err
	}
	return items, total, tx.Commit()
}

func (r *blogRepository) PublicPosts(ctx context.Context, page pagination.PaginationParams, locale string) ([]service.BlogSummary, int64, error) {
	return blogPage(ctx, r.db, page, "SELECT count(*) FROM blog_publications",
		"SELECT p.post_id,COALESCE(t.slug,p.slug),COALESCE(t.title,p.title),COALESCE(t.description,p.description),p.published_at,"+blogPublicationCoverField+`,
		COALESCE(t.locale,p.locale) FROM blog_publications p
		LEFT JOIN blog_translation_publications t ON t.post_id=p.post_id AND t.locale=$3
		ORDER BY p.published_at DESC,p.post_id DESC LIMIT $1 OFFSET $2`, blogPublicFieldsTo, locale)
}

func (r *blogRepository) PublicSlugs(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT slug FROM blog_publications
		UNION ALL SELECT slug FROM blog_translation_publications ORDER BY slug`)
	return collectRows(rows, err, func(s *string) []any { return []any{s} })
}

func (r *blogRepository) PublicSitemapEntries(ctx context.Context) ([]service.BlogSitemapEntry, error) {
	rows, err := r.db.QueryContext(ctx, `WITH variants AS (
		SELECT post_id, slug FROM blog_publications
		UNION ALL
		SELECT post_id, slug FROM blog_translation_publications
	)
	SELECT v.slug,
		CASE WHEN b.revision = p.revision THEN GREATEST(p.published_at, b.updated_at) ELSE p.published_at END,
		p.slug,
		p.locale,
		COALESCE((
			SELECT json_agg(json_build_object('locale', t.locale, 'slug', t.slug) ORDER BY t.locale)
			FROM blog_translation_publications t WHERE t.post_id = v.post_id
		), '[]'::json)
	FROM variants v
	JOIN blog_publications p ON p.post_id = v.post_id
	LEFT JOIN blog_posts b ON b.id = p.post_id
	ORDER BY v.slug`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	entries := make([]service.BlogSitemapEntry, 0)
	for rows.Next() {
		var entry service.BlogSitemapEntry
		var links []byte
		if err := rows.Scan(&entry.Slug, &entry.UpdatedAt, &entry.OriginalSlug, &entry.OriginalLocale, &links); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(links, &entry.Translations); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func (r *blogRepository) AdminPosts(ctx context.Context, page pagination.PaginationParams) ([]service.BlogAdminSummary, int64, error) {
	return blogPage(ctx, r.db, page, "SELECT count(*) FROM blog_posts",
		"SELECT "+blogAdminFields+blogAdminFrom+" ORDER BY b.updated_at DESC,b.id DESC LIMIT $1 OFFSET $2", blogAdminFieldsTo)
}

type blogQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readBlogPost(ctx context.Context, q blogQuerier, id int64) (*service.BlogPost, error) {
	var b service.BlogPost
	err := q.QueryRowContext(ctx, "SELECT "+blogAdminFields+",b.markdown"+blogAdminFrom+" WHERE b.id=$1", id).
		Scan(append(blogAdminFieldsTo(&b.BlogAdminSummary), &b.Markdown)...)
	return &b, blogError(err)
}

func (r *blogRepository) Post(ctx context.Context, id int64) (*service.BlogPost, error) {
	return readBlogPost(ctx, r.db, id)
}

func (r *blogRepository) PostBySlug(ctx context.Context, slug string) (*service.BlogPost, error) {
	normalized := strings.ToLower(strings.TrimSpace(slug))
	if !service.ValidBlogSlug(normalized) {
		return nil, service.ErrBlogNotFound
	}
	var b service.BlogPost
	err := r.db.QueryRowContext(ctx, "SELECT "+blogAdminFields+",b.markdown"+blogAdminFrom+" WHERE b.slug=$1", normalized).
		Scan(append(blogAdminFieldsTo(&b.BlogAdminSummary), &b.Markdown)...)
	return &b, blogError(err)
}

// Serialize editorial writes across nodes so a slug reserved by a draft or
// a still-live snapshot cannot be claimed by a second post.
func (r *blogRepository) write(ctx context.Context, id, revision int64, change func(*sql.Tx, *service.BlogPost) error) error {
	return r.blogTransaction(ctx, func(tx *sql.Tx) error {
		var current *service.BlogPost
		if id != 0 {
			var err error
			current, err = readBlogPost(ctx, tx, id)
			if err != nil {
				return err
			}
			if current.Revision != revision {
				return service.ErrBlogConflict
			}
		}
		return change(tx, current)
	})
}

func (r *blogRepository) blogTransaction(ctx context.Context, change func(*sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	const blogWriteLock int64 = 581296024761532516
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", blogWriteLock); err != nil {
		return err
	}
	if err := change(tx); err != nil {
		return blogError(err)
	}
	return blogError(tx.Commit())
}

func (r *blogRepository) SavePost(ctx context.Context, id int64, in service.BlogInput) (*service.BlogPost, error) {
	in, err := in.Normalize(id)
	if err != nil {
		return nil, err
	}
	var post *service.BlogPost
	err = r.write(ctx, id, in.Revision, func(tx *sql.Tx, current *service.BlogPost) error {
		cover := ""
		locale := ""
		if in.Locale != nil {
			locale = *in.Locale
		} else if current != nil {
			locale = current.Locale
		}
		if in.CoverImage != nil {
			cover = *in.CoverImage
		} else if current != nil {
			cover = current.CoverImage
		}
		refs, coverID, err := service.BlogImageReferences(in.Markdown, cover)
		if err != nil {
			return err
		}
		if err := checkBlogImages(ctx, tx, id, refs); err != nil {
			return err
		}
		var used bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM blog_publications WHERE slug=$1 AND post_id<>$2
			UNION ALL SELECT 1 FROM blog_translations WHERE slug=$1)`, in.Slug, id).Scan(&used); err != nil {
			return err
		}
		if used {
			return service.ErrBlogConflict
		}
		if id == 0 {
			err := tx.QueryRowContext(ctx, "INSERT INTO blog_posts(slug,title,description,markdown,locale) VALUES($1,$2,$3,$4,$5) RETURNING id",
				in.Slug, in.Title, in.Description, in.Markdown, locale).Scan(&id)
			if err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, "UPDATE blog_posts SET slug=$2,title=$3,description=$4,markdown=$5,cover_image_id=$6,locale=$7,revision=revision+1,updated_at=now() WHERE id=$1",
				id, in.Slug, in.Title, in.Description, in.Markdown, coverID, locale); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE blog_translations SET state='stale',claim_token=NULL,lease_until=NULL,last_error='source_changed'
				WHERE post_id=$1 AND source_hash<>$2 AND state IN ('queued','running')`, id, service.BlogSourceHash(in.BlogFields, locale, in.Markdown)); err != nil {
				return err
			}
		}
		post, err = readBlogPost(ctx, tx, id)
		return err
	})
	return post, err
}

func (r *blogRepository) SetPublished(ctx context.Context, id, revision int64, published bool) (*service.BlogPost, error) {
	if id <= 0 {
		return nil, service.ErrBlogNotFound
	}
	var post *service.BlogPost
	err := r.write(ctx, id, revision, func(tx *sql.Tx, current *service.BlogPost) error {
		if published && current.PublishedRevision == revision || !published && current.Status == "offline" {
			post = current
			return nil
		}
		status := "offline"
		if published {
			if strings.TrimSpace(current.Markdown) == "" {
				return service.ErrBlogInvalid
			}
			// Updating a published article preserves its original publication date.
			_, err := tx.ExecContext(ctx, `INSERT INTO blog_publications(post_id,slug,title,description,markdown,revision,cover_image_id,locale)
				SELECT id,slug,title,description,markdown,revision+1,cover_image_id,locale FROM blog_posts WHERE id=$1
				ON CONFLICT (post_id) DO UPDATE SET slug=excluded.slug,title=excluded.title,description=excluded.description,
					markdown=excluded.markdown,revision=excluded.revision,cover_image_id=excluded.cover_image_id,locale=excluded.locale`, id)
			if err != nil {
				return err
			}
			if err := promoteBlogTranslations(ctx, tx, current); err != nil {
				return err
			}
			status = "published"
		} else if _, err := tx.ExecContext(ctx, "DELETE FROM blog_publications WHERE post_id=$1", id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE blog_posts SET status=$2,revision=revision+1,updated_at=now() WHERE id=$1", id, status); err != nil {
			return err
		}
		var err error
		post, err = readBlogPost(ctx, tx, id)
		return err
	})
	return post, err
}

func (r *blogRepository) DeletePost(ctx context.Context, id, revision int64) error {
	if id <= 0 {
		return service.ErrBlogNotFound
	}
	return r.write(ctx, id, revision, func(tx *sql.Tx, _ *service.BlogPost) error {
		_, err := tx.ExecContext(ctx, "DELETE FROM blog_posts WHERE id=$1", id)
		return err
	})
}
