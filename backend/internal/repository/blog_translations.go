package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (r *blogRepository) Publication(ctx context.Context, slug string) (*service.BlogPublication, error) {
	return r.blogPublication(ctx, slug, true)
}

func (r *blogRepository) PublicMetadata(ctx context.Context, slug string) (*service.BlogPublication, error) {
	return r.blogPublication(ctx, slug, false)
}

func (r *blogRepository) blogPublication(ctx context.Context, slug string, withMarkdown bool) (*service.BlogPublication, error) {
	markdown := "''"
	if withMarkdown {
		markdown = "markdown"
	}
	var post service.BlogPublication
	var links []byte
	err := r.db.QueryRowContext(ctx, `WITH variant AS (
		SELECT post_id,slug,title,description,locale,`+markdown+` AS markdown FROM blog_publications WHERE slug=$1
		UNION ALL
		SELECT post_id,slug,title,description,locale,`+markdown+` FROM blog_translation_publications WHERE slug=$1
	)
	SELECT v.post_id,v.slug,v.title,v.description,p.published_at,`+blogPublicationCoverField+`,
		v.locale,
		CASE WHEN b.revision = p.revision THEN GREATEST(p.published_at, b.updated_at) ELSE p.published_at END,
		v.markdown,p.slug,p.locale,COALESCE((
			SELECT json_agg(json_build_object('locale',t.locale,'slug',t.slug) ORDER BY t.locale)
			FROM blog_translation_publications t WHERE t.post_id=v.post_id
		),'[]'::json)
	FROM variant v
	JOIN blog_publications p ON p.post_id=v.post_id
	LEFT JOIN blog_posts b ON b.id=p.post_id`, slug).
		Scan(append(blogPublicFieldsTo(&post.BlogSummary), &post.UpdatedAt, &post.Markdown, &post.OriginalSlug, &post.OriginalLocale, &links)...)
	if err != nil {
		return nil, blogError(err)
	}
	if err := json.Unmarshal(links, &post.Translations); err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *blogRepository) EnqueueBlogTranslations(ctx context.Context, id, revision int64, requested []string) ([]service.BlogTranslation, error) {
	if id <= 0 {
		return nil, service.ErrBlogNotFound
	}
	var items []service.BlogTranslation
	err := r.write(ctx, id, revision, func(tx *sql.Tx, current *service.BlogPost) error {
		locales, err := service.BlogTargetLocales(current.Locale, requested)
		if err != nil || strings.TrimSpace(current.Markdown) == "" {
			return service.ErrBlogInvalid
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO blog_translations(post_id,locale,source_hash)
			SELECT $1,unnest($2::text[]),$3
			ON CONFLICT (post_id,locale) DO UPDATE SET source_hash=excluded.source_hash,
				state='queued',attempts=0,next_attempt_at=now(),claim_token=NULL,lease_until=NULL,last_error=''
			WHERE blog_translations.source_hash<>excluded.source_hash OR blog_translations.state IN ('failed','stale')`,
			id, pq.Array(locales), current.TranslationSourceHash())
		if err != nil {
			return err
		}
		items, err = readBlogTranslations(ctx, tx, current)
		return err
	})
	return items, err
}

func (r *blogRepository) BlogTranslations(ctx context.Context, id int64) ([]service.BlogTranslation, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	post, err := readBlogPost(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	items, err := readBlogTranslations(ctx, tx, post)
	if err != nil {
		return nil, err
	}
	return items, tx.Commit()
}

func readBlogTranslations(ctx context.Context, tx *sql.Tx, post *service.BlogPost) ([]service.BlogTranslation, error) {
	rows, err := tx.QueryContext(ctx, `SELECT t.locale,
		CASE WHEN t.source_hash<>$2 THEN 'stale' ELSE t.state END,
		COALESCE(t.slug,''),t.title,COALESCE(p.slug,''),
		COALESCE(t.state='ready' AND p.title=t.title AND p.description=t.description AND p.markdown=t.markdown,false),
		t.last_error
	FROM blog_translations t LEFT JOIN blog_translation_publications p USING (post_id,locale)
	WHERE t.post_id=$1 ORDER BY t.locale`, post.ID, post.TranslationSourceHash())
	return collectRows(rows, err, func(item *service.BlogTranslation) []any {
		return []any{&item.Locale, &item.State, &item.Slug, &item.Title, &item.PublishedSlug, &item.CurrentIsLive, &item.LastError}
	})
}

func (r *blogRepository) ClaimBlogTranslation(ctx context.Context) (*service.BlogTranslationJob, error) {
	job := &service.BlogTranslationJob{Token: uuid.New()}
	err := r.db.QueryRowContext(ctx, `WITH next AS (
		SELECT post_id,locale FROM blog_translations
		WHERE (state='queued' AND next_attempt_at<=now()) OR (state='running' AND lease_until<=now())
		ORDER BY next_attempt_at,post_id,locale LIMIT 1 FOR UPDATE SKIP LOCKED
	)
	UPDATE blog_translations t SET state='running',attempts=t.attempts+1,claim_token=$1,lease_until=now()+INTERVAL '3 minutes'
	FROM next WHERE t.post_id=next.post_id AND t.locale=next.locale
	RETURNING t.post_id,t.locale,t.source_hash,t.attempts`, job.Token).
		Scan(&job.PostID, &job.Locale, &job.SourceHash, &job.Attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return job, nil
}

func (r *blogRepository) RenewBlogTranslation(ctx context.Context, job service.BlogTranslationJob) (bool, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE blog_translations SET lease_until=now()+INTERVAL '3 minutes'
		WHERE post_id=$1 AND locale=$2 AND claim_token=$3`, job.PostID, job.Locale, job.Token)
	if err != nil {
		return false, err
	}
	updated, err := result.RowsAffected()
	return updated == 1, err
}

func (r *blogRepository) FinishBlogTranslation(ctx context.Context, job service.BlogTranslationJob, result *service.BlogTranslationOutput, failure string) error {
	return r.blogTransaction(ctx, func(tx *sql.Tx) error {
		var slug string
		err := tx.QueryRowContext(ctx, `SELECT COALESCE(slug,'') FROM blog_translations
			WHERE post_id=$1 AND locale=$2 AND claim_token=$3 FOR UPDATE`, job.PostID, job.Locale, job.Token).Scan(&slug)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		post, err := readBlogPost(ctx, tx, job.PostID)
		if err != nil {
			return err
		}
		if post.TranslationSourceHash() != job.SourceHash {
			return finishBlogTranslationFailure(ctx, tx, job, "source_changed")
		}
		if failure != "" {
			return finishBlogTranslationFailure(ctx, tx, job, failure)
		}

		if slug == "" {
			slug, err = reserveBlogTranslationSlug(ctx, tx, job, result.Slug)
			if err != nil {
				return err
			}
		}
		refs, _, err := service.BlogImageReferences(result.Markdown, "")
		if err != nil {
			return finishBlogTranslationFailure(ctx, tx, job, "invalid_output")
		}
		if err := checkBlogImages(ctx, tx, post.ID, refs); err != nil {
			if errors.Is(err, service.ErrBlogInvalid) {
				return finishBlogTranslationFailure(ctx, tx, job, "invalid_output")
			}
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE blog_translations SET state='ready',slug=$3,title=$4,description=$5,markdown=$6,image_ids=$7,
			claim_token=NULL,lease_until=NULL,last_error='' WHERE post_id=$1 AND locale=$2`,
			job.PostID, job.Locale, slug, result.Title, result.Description, result.Markdown, pq.Array(refs))
		if err != nil || post.PublishedRevision == 0 {
			return err
		}

		var live service.BlogPost
		live.ID = post.ID
		err = tx.QueryRowContext(ctx, "SELECT slug,title,description,locale,markdown,"+blogCoverField+" FROM blog_publications WHERE post_id=$1", post.ID).
			Scan(&live.Slug, &live.Title, &live.Description, &live.Locale, &live.Markdown, &live.CoverImage)
		if err != nil {
			return err
		}
		if live.Locale == "" && service.BlogSourceHash(live.BlogFields, post.Locale, live.Markdown) == job.SourceHash {
			// Legacy publications did not store a locale. Annotate the live text only
			// when it exactly matches the revision used by this translation.
			live.Locale = post.Locale
			if _, err := tx.ExecContext(ctx, "UPDATE blog_publications SET locale=$2 WHERE post_id=$1", post.ID, live.Locale); err != nil {
				return err
			}
		}
		if live.TranslationSourceHash() == job.SourceHash {
			return promoteBlogTranslations(ctx, tx, &live)
		}
		return nil
	})
}

func finishBlogTranslationFailure(ctx context.Context, tx *sql.Tx, job service.BlogTranslationJob, failure string) error {
	state, attempts, delay := "failed", job.Attempts, 0
	switch {
	case failure == "source_changed":
		state = "stale"
	case failure == "interrupted":
		state, attempts, failure = "queued", max(0, attempts-1), ""
	case attempts < service.BlogTranslationMaxAttempts:
		state, delay = "queued", 20<<(attempts-1)
		if failure == "rate_limited" {
			delay *= 3
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE blog_translations SET state=$3,last_error=$4,attempts=$5,claim_token=NULL,lease_until=NULL,
		next_attempt_at=now()+$6*INTERVAL '1 second' WHERE post_id=$1 AND locale=$2`,
		job.PostID, job.Locale, state, failure, attempts, delay)
	return err
}

func reserveBlogTranslationSlug(ctx context.Context, tx *sql.Tx, job service.BlogTranslationJob, hint string) (string, error) {
	suffix := "-" + strings.ToLower(job.Locale)
	words := []rune(hint)
	for attempt := 0; ; attempt++ {
		tail := suffix
		if attempt > 0 {
			tail += "-" + strconv.FormatInt(job.PostID, 10)
			if attempt > 1 {
				tail += "-" + strconv.Itoa(attempt)
			}
		}
		slug := strings.TrimRight(string(words[:min(len(words), 96-len(tail))]), "-") + tail
		var used bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM blog_posts WHERE slug=$1 UNION ALL
			SELECT 1 FROM blog_publications WHERE slug=$1 UNION ALL
			SELECT 1 FROM blog_translations WHERE slug=$1)`, slug).Scan(&used); err != nil {
			return "", err
		}
		if !used {
			return slug, nil
		}
	}
}

func promoteBlogTranslations(ctx context.Context, tx *sql.Tx, post *service.BlogPost) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM blog_translation_publications WHERE post_id=$1 AND locale=$2", post.ID, post.Locale); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO blog_translation_publications(post_id,locale,slug,title,description,markdown,image_ids)
		SELECT post_id,locale,slug,title,description,markdown,image_ids FROM blog_translations
		WHERE post_id=$1 AND source_hash=$2 AND state='ready' AND locale<>$3
		ON CONFLICT (post_id,locale) DO UPDATE SET slug=excluded.slug,title=excluded.title,description=excluded.description,
			markdown=excluded.markdown,image_ids=excluded.image_ids`, post.ID, post.TranslationSourceHash(), post.Locale); err != nil {
		return err
	}
	refs, _, err := service.BlogImageReferences(post.Markdown, post.CoverImage)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM blog_publication_images WHERE post_id=$1", post.ID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO blog_publication_images(post_id,image_id)
		SELECT $1::bigint,unnest($2::uuid[]) UNION
		SELECT $1::bigint,unnest(image_ids) FROM blog_translation_publications WHERE post_id=$1`,
		post.ID, pq.Array(refs))
	return err
}
