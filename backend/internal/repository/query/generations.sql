-- name: CreateJob :one
INSERT INTO jobs (workspace_id, created_by, product_id, banner_id, quality, estimate_usd)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: FindGenerationsByKeys :many
SELECT cache_key, status FROM generations WHERE workspace_id = $1 AND cache_key = ANY(sqlc.arg(keys)::text[]);

-- name: QueueGeneration :execrows
-- New key: insert. Failed key: retry under this job. Queued/running/done key: leave untouched.
INSERT INTO generations (workspace_id, job_id, product_id, banner_id, scene, variant, quality, provider, model, width, height,
                         prompt, template_version, input_keys, input_hashes, cache_key, estimate_usd, inputs,
                         template_id, preview_template_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
ON CONFLICT (workspace_id, cache_key) DO UPDATE
SET status = 'queued', error = '', job_id = excluded.job_id, created_at = now(), started_at = NULL, finished_at = NULL,
    inputs = excluded.inputs, template_id = excluded.template_id, template_version = excluded.template_version
WHERE generations.status = 'failed';

-- name: MonthSpend :one
-- Money already charged this month plus estimates of work still waiting to run.
SELECT (coalesce(sum(cost_usd) FILTER (WHERE status = 'done' AND finished_at >= date_trunc('month', now())), 0)
      + coalesce(sum(estimate_usd) FILTER (WHERE status IN ('queued', 'running')), 0))::float8 AS spent
FROM generations WHERE workspace_id = $1;

-- name: ClaimGeneration :one
-- Next queued image whose workspace is below its concurrency limit.
UPDATE generations g
SET status = 'running', started_at = now(), attempts = g.attempts + 1
WHERE g.id = (
    SELECT q.id FROM generations q
    LEFT JOIN workspace_settings s ON s.workspace_id = q.workspace_id
    WHERE q.status = 'queued'
      AND (SELECT count(*) FROM generations r WHERE r.workspace_id = q.workspace_id AND r.status = 'running')
          < coalesce(s.concurrency, 5)
    ORDER BY q.created_at
    FOR UPDATE OF q SKIP LOCKED
    LIMIT 1
)
RETURNING g.*;

-- name: FinishGeneration :exec
UPDATE generations
SET status = 'done', output_key = $2, cost_usd = $3, cost_estimated = $4, finished_at = now()
WHERE id = $1;

-- name: FailGeneration :exec
UPDATE generations SET status = 'failed', error = $2, finished_at = now() WHERE id = $1;

-- name: RequeueRunning :execrows
-- On start-up: images interrupted by a restart go back to the queue.
UPDATE generations SET status = 'queued', started_at = NULL WHERE status = 'running';

-- name: ListProductGenerations :many
SELECT * FROM generations
WHERE product_id = $1 AND workspace_id = $2
ORDER BY scene, quality DESC, date_trunc('second', created_at) DESC, variant;

-- name: GetSourceForGeneration :one
SELECT key, sha256, mime FROM product_sources WHERE product_id = $1 AND scene = $2;

-- name: SetRender :exec
UPDATE generations
SET render_key = $2, render_sha256 = $3, render_finish = $4, render_error = '', rendered_at = now()
WHERE id = $1;

-- name: SetRenderError :exec
UPDATE generations SET render_error = $2 WHERE id = $1;

-- name: ListDoneGenerationsOfProduct :many
SELECT * FROM generations WHERE product_id = $1 AND workspace_id = $2 AND status = 'done' ORDER BY created_at;

-- name: CountActiveGenerations :one
SELECT count(*) FROM generations WHERE workspace_id = $1 AND status IN ('queued', 'running');

-- name: ListTemplatePreviews :many
SELECT * FROM generations
WHERE preview_template_id = $1 AND workspace_id = $2
ORDER BY created_at DESC, scene, variant
LIMIT 60;

-- name: GetGeneration :one
SELECT * FROM generations WHERE id = $1 AND workspace_id = $2;
