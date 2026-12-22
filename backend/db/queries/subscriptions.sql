-- name: CreateSubscription :exec
INSERT INTO subscriptions (company_id, complimentary)
VALUES (sqlc.arg(company_id), sqlc.arg(complimentary))
ON CONFLICT (company_id) DO UPDATE SET complimentary = EXCLUDED.complimentary, updated_at = now();

-- name: GetSubscriptionForCompany :one
SELECT * FROM subscriptions
WHERE company_id = sqlc.arg(company_id);

-- name: SyncSubscription :execrows
UPDATE subscriptions
SET status = sqlc.arg(status), paid_until = sqlc.arg(paid_until), customer_id = sqlc.arg(customer_id),
    subscription_id = sqlc.arg(subscription_id), updated_at = now()
WHERE company_id = sqlc.arg(company_id);
