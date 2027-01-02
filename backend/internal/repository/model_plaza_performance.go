package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"golang.org/x/sync/singleflight"
)

func (r *channelMonitorV2Repository) GetModelPerformance(ctx context.Context, filter service.ChannelMonitorV2Filter, cfg service.ChannelMonitorV2Config) (service.PlazaPerformanceFacts, error) {
	var result service.PlazaPerformanceFacts
	groupIDs, empty := channelMonitorV2ScopedGroupIDs(filter, cfg)
	if empty || len(groupIDs) == 0 || len(filter.Platforms) != 1 || filter.ExactModel == "" {
		return result, nil
	}
	platform := filter.Platforms[0]
	if !containsString(channelMonitorV2EnabledPlatforms(cfg), platform) || !channelMonitorV2ModelSelected(filter, cfg, platform, filter.ExactModel) {
		return result, nil
	}
	coverage, err := r.loadCoverage(ctx, filter)
	if err != nil {
		return result, err
	}
	effectiveFilter := channelMonitorV2CommonCoverageFilter(filter, *coverage)
	if !effectiveFilter.Start.Before(effectiveFilter.End) {
		return result, nil
	}
	facts, err := r.loadFacts(ctx, effectiveFilter, cfg, true)
	if err != nil || len(facts) == 0 {
		return result, err
	}
	ignoredByDimension, _, err := r.loadIgnoredErrorCountsByMatrixKey(ctx, effectiveFilter, cfg, service.ChannelMonitorV2GroupByPlatformGroupModel)
	if err != nil {
		return result, err
	}

	// Multiple case variants in V2 can collapse to one model identity. Combine
	// by group and bucket before removing ignored counts so each error is only
	// subtracted once.
	type bucketKey struct {
		group int64
		start string
	}
	samples := make(map[bucketKey]service.PlazaPerformanceSample)
	generationModels := make(map[string]struct{})
	for _, fact := range facts {
		if fact.Platform != platform || channelMonitorV2ModelIdentity(fact.Model) != filter.ExactModel || !slices.Contains(groupIDs, fact.GroupID) {
			continue
		}
		key := bucketKey{group: fact.GroupID, start: fact.BucketStart}
		sample, exists := samples[key]
		if !exists {
			start, err := time.Parse(time.RFC3339Nano, fact.BucketStart)
			if err != nil {
				return result, err
			}
			sample = service.PlazaPerformanceSample{GroupID: fact.GroupID, BucketStart: start}
		}
		sample.Successes += fact.Success
		sample.Failures += fact.Errors
		sample.TTFTSumMs += fact.TTFTSum
		sample.TTFTCount += fact.TTFTCount
		sample.LatencySumMs += fact.DurationSum
		sample.LatencyCount += fact.DurationCount
		samples[key] = sample
		if fact.Output > 0 && fact.TTFTCount > 0 && fact.DurationCount > 0 {
			generationModels[fact.Model] = struct{}{}
		}
	}
	result.Buckets = make([]service.PlazaPerformanceSample, 0, len(samples))
	for key, sample := range samples {
		id := channelMonitorV2MatrixDimensionKey(service.ChannelMonitorV2GroupByPlatformGroupModel, cfg, platform, key.group, filter.ExactModel)
		sample.Failures = max(0, sample.Failures-ignoredByDimension[id][key.start])
		result.Buckets = append(result.Buckets, sample)
	}
	if len(generationModels) > 0 {
		models := make([]string, 0, len(generationModels))
		for model := range generationModels {
			models = append(models, model)
		}
		slices.Sort(models)
		// The fixed rollups omit a leading bucket if common coverage starts
		// partway through it. Use that same lower boundary for the raw sums.
		if start := effectiveFilter.Start.Truncate(filter.Bucket); start.Before(effectiveFilter.Start) {
			effectiveFilter.Start = start.Add(filter.Bucket)
		}
		result.Generation, err = r.cachedModelPlazaGeneration(ctx, effectiveFilter, platform, groupIDs, models)
		if err != nil {
			return result, fmt.Errorf("load model output speed: %w", err)
		}
	}
	return result, nil
}

type plazaTPSCacheEntry struct {
	rates   map[int64]service.PlazaPerformanceGeneration
	expires time.Time
}

type plazaTPSCache struct {
	mu      sync.Mutex
	entries map[string]plazaTPSCacheEntry
	load    singleflight.Group
}

func (c *plazaTPSCache) get(key string) (map[int64]service.PlazaPerformanceGeneration, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	return entry.rates, ok && time.Now().Before(entry.expires)
}

func (c *plazaTPSCache) put(key string, rates map[int64]service.PlazaPerformanceGeneration) {
	const limit = 128
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]plazaTPSCacheEntry)
	}
	now := time.Now()
	oldestKey := ""
	oldest := now.Add(time.Minute)
	for currentKey, entry := range c.entries {
		if !now.Before(entry.expires) {
			delete(c.entries, currentKey)
		} else if entry.expires.Before(oldest) {
			oldestKey, oldest = currentKey, entry.expires
		}
	}
	if len(c.entries) >= limit {
		delete(c.entries, oldestKey)
	}
	c.entries[key] = plazaTPSCacheEntry{rates: rates, expires: now.Add(45 * time.Second)}
}

func (r *channelMonitorV2Repository) cachedModelPlazaGeneration(ctx context.Context, filter service.ChannelMonitorV2Filter, platform string, groupIDs []int64, models []string) (map[int64]service.PlazaPerformanceGeneration, error) {
	if !filter.Start.Before(filter.End) {
		return nil, nil
	}
	groupIDs = slices.Clone(groupIDs)
	slices.Sort(groupIDs)
	key := fmt.Sprintf("%s/%d/%d/%v/%q", platform, filter.Start.Unix(), filter.End.Unix(), groupIDs, models)
	if rates, ok := r.plazaTPS.get(key); ok {
		return rates, nil
	}
	pending := r.plazaTPS.load.DoChan(key, func() (any, error) {
		if rates, ok := r.plazaTPS.get(key); ok {
			return rates, nil
		}
		queryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		rates, err := r.loadModelPlazaGeneration(queryCtx, filter, platform, groupIDs, models)
		if errors.Is(queryCtx.Err(), context.DeadlineExceeded) {
			// Continue serving latency and availability if the optional,
			// indexed throughput query exceeds its budget.
			rates, err = nil, nil
		}
		if err == nil {
			r.plazaTPS.put(key, rates)
		}
		return rates, err
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-pending:
		rates, _ := result.Val.(map[int64]service.PlazaPerformanceGeneration)
		return rates, result.Err
	}
}

func (r *channelMonitorV2Repository) loadModelPlazaGeneration(ctx context.Context, filter service.ChannelMonitorV2Filter, platform string, groupIDs []int64, models []string) (map[int64]service.PlazaPerformanceGeneration, error) {
	// Use the exact model spellings present in the scoped rollups to retain
	// the effective-requested-model index (migration 226). Both the output
	// and elapsed generation time must come from the same measured request.
	rows, err := r.db.QueryContext(ctx, `
		SELECT ul.group_id, SUM(ul.output_tokens), SUM(ul.duration_ms::bigint - ul.first_token_ms)
		FROM usage_logs ul
		LEFT JOIN groups g ON g.id = ul.group_id
		LEFT JOIN accounts a ON a.id = ul.account_id
		WHERE COALESCE(NULLIF(BTRIM(ul.requested_model), ''), ul.model) = ANY($1)
		  AND ul.created_at >= $2 AND ul.created_at < $3
		  AND ul.group_id = ANY($4)
		  AND `+channelMonitorV2PlatformSQL+` = $5
		  AND `+usageLogSuccessFilterUL+`
		  AND COALESCE(ul.request_type, 0) NOT IN (4, 6)
		  AND ul.output_tokens > 0 AND ul.first_token_ms >= 0 AND ul.duration_ms > ul.first_token_ms
		GROUP BY ul.group_id`, pq.Array(models), filter.Start, filter.End, pq.Array(groupIDs), platform)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := make(map[int64]service.PlazaPerformanceGeneration)
	for rows.Next() {
		var id int64
		var generation service.PlazaPerformanceGeneration
		if err := rows.Scan(&id, &generation.OutputTokens, &generation.DurationMs); err != nil {
			return nil, err
		}
		result[id] = generation
	}
	return result, rows.Err()
}

type plazaLivePerformanceCacheEntry struct {
	facts   service.PlazaPerformanceFacts
	expires time.Time
}

type plazaLivePerformanceCache struct {
	mu      sync.Mutex
	entries map[string]plazaLivePerformanceCacheEntry
	load    singleflight.Group
}

func (c *plazaLivePerformanceCache) get(key string) (service.PlazaPerformanceFacts, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	return entry.facts, ok && time.Now().Before(entry.expires)
}

func (c *plazaLivePerformanceCache) put(key string, facts service.PlazaPerformanceFacts) {
	const limit = 128
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]plazaLivePerformanceCacheEntry)
	}
	now := time.Now()
	oldestKey := ""
	oldest := now.Add(time.Minute)
	for currentKey, entry := range c.entries {
		if !now.Before(entry.expires) {
			delete(c.entries, currentKey)
		} else if entry.expires.Before(oldest) {
			oldestKey, oldest = currentKey, entry.expires
		}
	}
	if len(c.entries) >= limit {
		delete(c.entries, oldestKey)
	}
	c.entries[key] = plazaLivePerformanceCacheEntry{facts: facts, expires: now.Add(45 * time.Second)}
}

// GetModelPerformanceLive aggregates real request telemetry directly from
// usage_logs + ops_error_logs for a single model when Channel Monitor runs in
// V1 active-probe mode (so V2 rollup tables are paused). Results are cached per
// (platform, range, model, group set) for 45s behind singleflight.
func (r *channelMonitorV2Repository) GetModelPerformanceLive(ctx context.Context, filter service.ChannelMonitorV2Filter) (service.PlazaPerformanceFacts, error) {
	var empty service.PlazaPerformanceFacts
	if r == nil || r.db == nil || len(filter.AllowedGroupIDs) == 0 || len(filter.Platforms) != 1 || filter.ExactModel == "" || filter.Bucket <= 0 || !filter.Start.Before(filter.End) {
		return empty, nil
	}
	platform := filter.Platforms[0]
	groupIDs := slices.Clone(filter.AllowedGroupIDs)
	slices.Sort(groupIDs)
	bucketSeconds := int64(filter.Bucket / time.Second)
	if bucketSeconds <= 0 {
		return empty, nil
	}
	key := fmt.Sprintf("%s/%s/%d/%d/%d/%v/%s", platform, filter.Range, filter.Start.Unix(), filter.End.Unix(), bucketSeconds, groupIDs, filter.ExactModel)
	if cached, ok := r.plazaLive.get(key); ok {
		return cached, nil
	}
	pending := r.plazaLive.load.DoChan(key, func() (any, error) {
		if cached, ok := r.plazaLive.get(key); ok {
			return cached, nil
		}
		queryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		facts, err := r.queryModelPerformanceLive(queryCtx, filter, platform, groupIDs, bucketSeconds)
		if errors.Is(queryCtx.Err(), context.DeadlineExceeded) {
			return empty, nil
		}
		if err == nil {
			r.plazaLive.put(key, facts)
		}
		return facts, err
	})
	select {
	case <-ctx.Done():
		return empty, ctx.Err()
	case res := <-pending:
		if res.Err != nil {
			return empty, res.Err
		}
		facts, _ := res.Val.(service.PlazaPerformanceFacts)
		return facts, nil
	}
}

func (r *channelMonitorV2Repository) queryModelPerformanceLive(
	ctx context.Context,
	filter service.ChannelMonitorV2Filter,
	platform string,
	groupIDs []int64,
	bucketSeconds int64,
) (service.PlazaPerformanceFacts, error) {
	type bucketKey struct {
		group int64
		start int64
	}
	samples := make(map[bucketKey]service.PlazaPerformanceSample)
	generation := make(map[int64]service.PlazaPerformanceGeneration)

	usageRows, err := r.db.QueryContext(ctx, `
		SELECT COALESCE(ul.group_id, 0) AS group_id,
		       to_timestamp(floor(extract(epoch from ul.created_at) / $5) * $5) AS bucket_start,
		       COUNT(DISTINCT COALESCE(NULLIF(ul.request_id, ''), 'usage:' || ul.id::text)) AS successes,
		       COALESCE(SUM(ul.first_token_ms) FILTER (WHERE ul.first_token_ms IS NOT NULL AND ul.first_token_ms >= 0), 0) AS ttft_sum_ms,
		       COUNT(ul.first_token_ms) FILTER (WHERE ul.first_token_ms IS NOT NULL AND ul.first_token_ms >= 0) AS ttft_count,
		       COALESCE(SUM(ul.duration_ms) FILTER (WHERE ul.duration_ms IS NOT NULL AND ul.duration_ms >= 0), 0) AS latency_sum_ms,
		       COUNT(ul.duration_ms) FILTER (WHERE ul.duration_ms IS NOT NULL AND ul.duration_ms >= 0) AS latency_count,
		       COALESCE(SUM(ul.output_tokens) FILTER (WHERE ul.output_tokens > 0 AND ul.first_token_ms >= 0 AND ul.duration_ms > ul.first_token_ms), 0) AS gen_output_tokens,
		       COALESCE(SUM(ul.duration_ms::bigint - ul.first_token_ms) FILTER (WHERE ul.output_tokens > 0 AND ul.first_token_ms >= 0 AND ul.duration_ms > ul.first_token_ms), 0) AS gen_duration_ms
		FROM usage_logs ul
		LEFT JOIN groups g ON g.id = ul.group_id
		LEFT JOIN accounts a ON a.id = ul.account_id
		WHERE ul.created_at >= $1 AND ul.created_at < $2
		  AND ul.group_id = ANY($3)
		  AND `+channelMonitorV2PlatformSQL+` = $4
		  AND lower(COALESCE(NULLIF(BTRIM(ul.requested_model), ''), ul.model)) = $6
		  AND `+usageLogSuccessFilterUL+`
		  AND COALESCE(ul.request_type, 0) NOT IN (4, 6)
		GROUP BY 1, 2`,
		filter.Start, filter.End, pq.Array(groupIDs), platform, bucketSeconds, filter.ExactModel,
	)
	if err != nil {
		return service.PlazaPerformanceFacts{}, fmt.Errorf("load live model performance usage: %w", err)
	}
	defer func() { _ = usageRows.Close() }()
	for usageRows.Next() {
		var (
			groupID         int64
			bucketStart     time.Time
			successes       int64
			ttftSum         int64
			ttftCount       int64
			latencySum      int64
			latencyCount    int64
			genOutputTokens int64
			genDurationMs   int64
		)
		if err := usageRows.Scan(
			&groupID, &bucketStart, &successes,
			&ttftSum, &ttftCount, &latencySum, &latencyCount,
			&genOutputTokens, &genDurationMs,
		); err != nil {
			return service.PlazaPerformanceFacts{}, fmt.Errorf("scan live model performance usage: %w", err)
		}
		bucketUTC := bucketStart.UTC()
		key := bucketKey{group: groupID, start: bucketUTC.Unix()}
		sample := samples[key]
		sample.GroupID = groupID
		sample.BucketStart = bucketUTC
		sample.Successes += successes
		sample.TTFTSumMs += ttftSum
		sample.TTFTCount += ttftCount
		sample.LatencySumMs += latencySum
		sample.LatencyCount += latencyCount
		samples[key] = sample
		if genOutputTokens > 0 && genDurationMs > 0 {
			gen := generation[groupID]
			gen.OutputTokens += genOutputTokens
			gen.DurationMs += genDurationMs
			generation[groupID] = gen
		}
	}
	if err := usageRows.Err(); err != nil {
		return service.PlazaPerformanceFacts{}, fmt.Errorf("iterate live model performance usage: %w", err)
	}

	errorRows, err := r.db.QueryContext(ctx, `
		SELECT COALESCE(e.group_id, 0) AS group_id,
		       to_timestamp(floor(extract(epoch from e.created_at) / $5) * $5) AS bucket_start,
		       COUNT(DISTINCT COALESCE(NULLIF(e.request_id, ''), 'error:' || e.id::text)) AS failures
		FROM ops_error_logs e
		LEFT JOIN groups g ON g.id = e.group_id
		LEFT JOIN accounts a ON a.id = e.account_id
		WHERE e.created_at >= $1 AND e.created_at < $2
		  AND e.group_id = ANY($3)
		  AND lower(CASE
		    WHEN g.platform = 'composite' THEN COALESCE(NULLIF(TRIM(a.platform), ''), NULLIF(NULLIF(lower(TRIM(e.platform)), ''), 'composite'), 'unknown')
		    ELSE COALESCE(NULLIF(TRIM(e.platform), ''), 'unknown')
		  END) = $4
		  AND lower(COALESCE(NULLIF(BTRIM(e.requested_model), ''), e.model)) = $6
		  AND NOT e.is_count_tokens
		  AND COALESCE(e.status_code, 0) >= 400
		  AND COALESCE(e.status_code, 0) NOT IN (400, 401, 403, 404, 422, 499)
		GROUP BY 1, 2`,
		filter.Start, filter.End, pq.Array(groupIDs), platform, bucketSeconds, filter.ExactModel,
	)
	if err != nil {
		return service.PlazaPerformanceFacts{}, fmt.Errorf("load live model performance errors: %w", err)
	}
	defer func() { _ = errorRows.Close() }()
	for errorRows.Next() {
		var (
			groupID     int64
			bucketStart time.Time
			failures    int64
		)
		if err := errorRows.Scan(&groupID, &bucketStart, &failures); err != nil {
			return service.PlazaPerformanceFacts{}, fmt.Errorf("scan live model performance errors: %w", err)
		}
		bucketUTC := bucketStart.UTC()
		key := bucketKey{group: groupID, start: bucketUTC.Unix()}
		sample := samples[key]
		sample.GroupID = groupID
		sample.BucketStart = bucketUTC
		sample.Failures += failures
		samples[key] = sample
	}
	if err := errorRows.Err(); err != nil {
		return service.PlazaPerformanceFacts{}, fmt.Errorf("iterate live model performance errors: %w", err)
	}

	buckets := make([]service.PlazaPerformanceSample, 0, len(samples))
	for _, sample := range samples {
		buckets = append(buckets, sample)
	}
	var genOut map[int64]service.PlazaPerformanceGeneration
	if len(generation) > 0 {
		genOut = generation
	}
	return service.PlazaPerformanceFacts{
		Buckets:    buckets,
		Generation: genOut,
	}, nil
}
