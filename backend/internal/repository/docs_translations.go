package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (r *docsRepository) EnqueueDocTranslations(ctx context.Context, id, revision int64, requested []string) ([]service.DocTranslation, error) {
	if id <= 0 {
		return nil, service.ErrDocNotFound
	}
	var items []service.DocTranslation
	err := r.write(ctx, func(tx *sql.Tx) error {
		if err := checkDocRevision(ctx, tx, id, revision); err != nil {
			return err
		}
		current, err := scanDocArticle(tx.QueryRowContext(ctx, docAdminArticle, id))
		if err != nil {
			return err
		}
		locales, err := service.DocTargetLocales(current.Locale, requested)
		if err != nil || strings.TrimSpace(current.Markdown) == "" {
			return service.ErrDocInvalid
		}
		if _, err := tx.ExecContext(ctx, `UPDATE docs_articles SET locale=$2 WHERE id=$1 AND locale=''`, id, current.Locale); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO docs_translations(article_id,locale,source_hash)
			SELECT $1,unnest($2::text[]),$3
			ON CONFLICT (article_id,locale) DO UPDATE SET source_hash=excluded.source_hash,
				state='queued',attempts=0,next_attempt_at=now(),claim_token=NULL,lease_until=NULL,last_error=''
			WHERE docs_translations.source_hash<>excluded.source_hash OR docs_translations.state IN ('failed','stale')`,
			id, pq.Array(locales), current.TranslationSourceHash())
		if err != nil {
			return err
		}
		items, err = readDocTranslations(ctx, tx, current)
		return err
	})
	return items, err
}

func (r *docsRepository) DocTranslations(ctx context.Context, id int64) ([]service.DocTranslation, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	article, err := scanDocArticle(tx.QueryRowContext(ctx, docAdminArticle, id))
	if err != nil {
		return nil, err
	}
	items, err := readDocTranslations(ctx, tx, article)
	if err != nil {
		return nil, err
	}
	return items, tx.Commit()
}

func readDocTranslations(ctx context.Context, tx *sql.Tx, article *service.DocArticle) ([]service.DocTranslation, error) {
	rows, err := tx.QueryContext(ctx, `SELECT t.locale,
		CASE WHEN t.source_hash<>$2 THEN 'stale' ELSE t.state END,
		t.title,
		(p.article_id IS NOT NULL),
		COALESCE(
			t.state='ready' AND t.source_hash=$2 AND
			p.title=t.title AND p.description=t.description AND p.markdown=t.markdown AND
			p.seo_title=t.seo_title AND p.seo_description=t.seo_description,
			false
		),
		t.last_error
	FROM docs_translations t
	LEFT JOIN docs_translation_publications p USING (article_id, locale)
	WHERE t.article_id=$1
	ORDER BY t.locale`, article.ID, article.TranslationSourceHash())
	return collectRows(rows, err, func(item *service.DocTranslation) []any {
		return []any{&item.Locale, &item.State, &item.Title, &item.Published, &item.CurrentIsLive, &item.LastError}
	})
}

func (r *docsRepository) ClaimDocTranslation(ctx context.Context) (*service.DocTranslationJob, error) {
	job := &service.DocTranslationJob{Token: uuid.New()}
	err := r.db.QueryRowContext(ctx, `WITH next AS (
		SELECT article_id, locale FROM docs_translations
		WHERE (state='queued' AND next_attempt_at<=now()) OR (state='running' AND lease_until<=now())
		ORDER BY next_attempt_at, article_id, locale LIMIT 1 FOR UPDATE SKIP LOCKED
	)
	UPDATE docs_translations t SET state='running', attempts=t.attempts+1, claim_token=$1, lease_until=now()+INTERVAL '3 minutes'
	FROM next WHERE t.article_id=next.article_id AND t.locale=next.locale
	RETURNING t.article_id, t.locale, t.source_hash, t.attempts`, job.Token).
		Scan(&job.ArticleID, &job.Locale, &job.SourceHash, &job.Attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return job, nil
}

func (r *docsRepository) RenewDocTranslation(ctx context.Context, job service.DocTranslationJob) (bool, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE docs_translations SET lease_until=now()+INTERVAL '3 minutes'
		WHERE article_id=$1 AND locale=$2 AND claim_token=$3`, job.ArticleID, job.Locale, job.Token)
	if err != nil {
		return false, err
	}
	updated, err := result.RowsAffected()
	return updated == 1, err
}

func (r *docsRepository) FinishDocTranslation(ctx context.Context, job service.DocTranslationJob, result *service.DocTranslationOutput, failure string) error {
	return r.write(ctx, func(tx *sql.Tx) error {
		var exists bool
		err := tx.QueryRowContext(ctx, `SELECT true FROM docs_translations
			WHERE article_id=$1 AND locale=$2 AND claim_token=$3 FOR UPDATE`, job.ArticleID, job.Locale, job.Token).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		article, err := scanDocArticle(tx.QueryRowContext(ctx, docAdminArticle, job.ArticleID))
		if err != nil {
			return err
		}
		if article.TranslationSourceHash() != job.SourceHash {
			return finishDocTranslationFailure(ctx, tx, job, "source_changed")
		}
		if failure != "" || result == nil {
			if failure == "" {
				failure = "invalid_output"
			}
			return finishDocTranslationFailure(ctx, tx, job, failure)
		}

		refs, err := service.DocImageReferences(result.Markdown)
		if err != nil {
			return finishDocTranslationFailure(ctx, tx, job, "invalid_output")
		}
		if err := checkDocImages(ctx, tx, article.ID, refs); err != nil {
			if errors.Is(err, service.ErrDocInvalid) {
				return finishDocTranslationFailure(ctx, tx, job, "invalid_output")
			}
			return err
		}

		_, err = tx.ExecContext(ctx, `UPDATE docs_translations
			SET state='ready', title=$3, description=$4, markdown=$5, seo_title=$6, seo_description=$7, image_ids=$8,
				claim_token=NULL, lease_until=NULL, last_error=''
			WHERE article_id=$1 AND locale=$2`,
			job.ArticleID, job.Locale, result.Title, result.Description, result.Markdown, result.SEOTitle, result.SEODescription, pq.Array(refs))
		if err != nil || article.PublishedRevision == 0 {
			return err
		}

		var live service.DocArticle
		live.ID = article.ID
		err = tx.QueryRowContext(ctx, `SELECT title, description, seo_title, seo_description, locale, markdown
			FROM docs_publications WHERE article_id=$1`, article.ID).
			Scan(&live.Title, &live.Description, &live.SEOTitle, &live.SEODescription, &live.Locale, &live.Markdown)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if live.Locale == "" && service.DocSourceHash(live.Title, live.Description, live.SEOTitle, live.SEODescription, article.Locale, live.Markdown) == job.SourceHash {
			live.Locale = article.Locale
			if _, err := tx.ExecContext(ctx, `UPDATE docs_publications SET locale=$2 WHERE article_id=$1`, article.ID, live.Locale); err != nil {
				return err
			}
		} else {
			live.Locale = service.EffectiveDocLocale(live.Locale, live.Title, live.Markdown)
		}
		if live.TranslationSourceHash() == job.SourceHash {
			baseImages, err := service.DocImageReferences(live.Markdown)
			if err != nil {
				return err
			}
			return promoteDocTranslations(ctx, tx, &live, baseImages)
		}
		return nil
	})
}

func finishDocTranslationFailure(ctx context.Context, tx *sql.Tx, job service.DocTranslationJob, failure string) error {
	state, attempts, delay := "failed", job.Attempts, 0
	switch {
	case failure == "source_changed":
		state = "stale"
	case failure == "interrupted":
		state, attempts, failure = "queued", max(0, attempts-1), ""
	case attempts < service.DocTranslationMaxAttempts:
		state, delay = "queued", 20<<(attempts-1)
		if failure == "rate_limited" {
			delay *= 3
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE docs_translations
		SET state=$3, last_error=$4, attempts=$5, claim_token=NULL, lease_until=NULL,
			next_attempt_at=now()+$6*INTERVAL '1 second'
		WHERE article_id=$1 AND locale=$2`,
		job.ArticleID, job.Locale, state, failure, attempts, delay)
	return err
}

func checkDocImages(ctx context.Context, tx *sql.Tx, articleID int64, refs []uuid.UUID) error {
	if len(refs) == 0 {
		return nil
	}
	var found int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM docs_images WHERE article_id=$1 AND id = ANY($2::uuid[])`,
		articleID, pq.Array(refs)).Scan(&found); err != nil {
		return err
	}
	if found != len(refs) {
		return service.ErrDocInvalid
	}
	return nil
}

func promoteDocTranslations(ctx context.Context, tx *sql.Tx, article *service.DocArticle, baseImages []uuid.UUID) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM docs_translation_publications WHERE article_id=$1 AND locale=$2`, article.ID, article.Locale); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO docs_translation_publications(
			article_id, locale, title, description, markdown, seo_title, seo_description, image_ids, published_at
		)
		SELECT article_id, locale, title, description, markdown, seo_title, seo_description, image_ids, now()
		FROM docs_translations
		WHERE article_id=$1 AND source_hash=$2 AND state='ready' AND locale<>$3
		ON CONFLICT (article_id, locale) DO UPDATE SET
			title=excluded.title,
			description=excluded.description,
			markdown=excluded.markdown,
			seo_title=excluded.seo_title,
			seo_description=excluded.seo_description,
			image_ids=excluded.image_ids,
			published_at=now()`,
		article.ID, article.TranslationSourceHash(), article.Locale); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM docs_publication_images WHERE article_id=$1`, article.ID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO docs_publication_images(article_id, image_id)
		SELECT $1::bigint, unnest($2::uuid[])
		UNION
		SELECT $1::bigint, unnest(image_ids) FROM docs_translation_publications WHERE article_id=$1`,
		article.ID, pq.Array(baseImages))
	return err
}
