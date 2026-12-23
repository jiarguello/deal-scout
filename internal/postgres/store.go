// Package postgres keeps products, prices and decisions in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jiarguello/deal-scout/internal/curation"
	"github.com/jiarguello/deal-scout/internal/deal"
)

const (
	historyWindow = 90 * 24 * time.Hour
	repeatWindow  = 7 * 24 * time.Hour
	// timeZone defines where one day of price history ends.
	timeZone = "America/Sao_Paulo"
)

// Store implements curation.Store.
type Store struct {
	pool *pgxpool.Pool
}

// Open connects and checks that the database answers.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, errors.New("DATABASE_URL inválida") // the original error may show the password
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar ao banco: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Close releases the connections.
func (s *Store) Close() { s.pool.Close() }

// Record saves one captured price and, when judge says so, one suggestion.
// Everything happens in a single transaction.
func (s *Store) Record(ctx context.Context, o deal.Offer, ttl time.Duration, judge curation.Judge) (deal.Assessment, error) {
	var a deal.Assessment
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// The upsert locks the product row, so two runs take turns here.
		productID, err := upsertProduct(ctx, tx, o)
		if err != nil {
			return err
		}
		lows, err := dailyLows(ctx, tx, productID, o.CapturedAt)
		if err != nil {
			return err
		}
		pointID, err := insertPrice(ctx, tx, productID, o)
		if err != nil {
			return err
		}
		// A pending suggestion with another price no longer describes the offer.
		if _, err := tx.Exec(ctx, `
			UPDATE deals d SET status = 'expired'
			FROM price_points p
			WHERE p.id = d.price_point_id AND d.product_id = $1 AND d.status = 'pending'
			  AND (p.effective_cents <> $2 OR d.expires_at <= $3)`,
			productID, o.EffectiveCents(), o.CapturedAt); err != nil {
			return err
		}
		last, err := lastDecided(ctx, tx, productID, o.CapturedAt)
		if err != nil {
			return err
		}
		a = judge(deal.Summarize(lows), last)
		if !a.Suggest {
			return nil
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO deals (product_id, price_point_id, verdict, reason, highlight, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			productID, pointID, a.Verdict, a.Reason, a.Highlight, o.CapturedAt, o.CapturedAt.Add(ttl))
		return err
	})
	if err != nil {
		return deal.Assessment{}, fmt.Errorf("record %s/%s: %w", o.Marketplace, o.ExternalID, err)
	}
	return a, nil
}

// AddPrice saves a price without judging it. It is used to load past prices.
func (s *Store) AddPrice(ctx context.Context, o deal.Offer) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		id, err := upsertProduct(ctx, tx, o)
		if err != nil {
			return err
		}
		_, err = insertPrice(ctx, tx, id, o)
		return err
	})
}

func upsertProduct(ctx context.Context, tx pgx.Tx, o deal.Offer) (id int64, err error) {
	err = tx.QueryRow(ctx, `
		INSERT INTO products (marketplace, external_id, title, url, first_seen, last_seen)
		VALUES ($1, $2, $3, $4, $5, $5)
		ON CONFLICT (marketplace, external_id) DO UPDATE
		SET title = excluded.title, url = excluded.url,
		    last_seen = greatest(products.last_seen, excluded.last_seen)
		RETURNING id`,
		o.Marketplace, o.ExternalID, o.Title, o.URL, o.CapturedAt).Scan(&id)
	return id, err
}

func insertPrice(ctx context.Context, tx pgx.Tx, productID int64, o deal.Offer) (id int64, err error) {
	err = tx.QueryRow(ctx, `
		INSERT INTO price_points (product_id, price_cents, original_cents, shipping_cents, effective_cents, captured_at)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		productID, o.PriceCents, o.OriginalCents, o.ShippingCents, o.EffectiveCents(), o.CapturedAt).Scan(&id)
	return id, err
}

// dailyLows returns the lowest price of each day before the day of now.
func dailyLows(ctx context.Context, tx pgx.Tx, productID int64, now time.Time) ([]int64, error) {
	rows, err := tx.Query(ctx, `
		SELECT min(effective_cents) FROM price_points
		WHERE product_id = $1 AND captured_at >= $2
		  AND (captured_at AT TIME ZONE $4)::date < ($3::timestamptz AT TIME ZONE $4)::date
		GROUP BY (captured_at AT TIME ZONE $4)::date`,
		productID, now.Add(-historyWindow), now, timeZone)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// lastDecided returns the price of the latest suggestion still worth
// remembering, or nil. Expired ones do not count: nobody decided on them.
func lastDecided(ctx context.Context, tx pgx.Tx, productID int64, now time.Time) (*int64, error) {
	var cents int64
	err := tx.QueryRow(ctx, `
		SELECT p.effective_cents FROM deals d JOIN price_points p ON p.id = d.price_point_id
		WHERE d.product_id = $1 AND d.status <> 'expired' AND d.created_at > $2
		ORDER BY d.created_at DESC, d.id DESC LIMIT 1`,
		productID, now.Add(-repeatWindow)).Scan(&cents)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &cents, err
}

const selectDeal = `
	SELECT d.id, pr.marketplace, pr.title, pr.url, p.effective_cents, p.shipping_cents IS NOT NULL,
	       d.reason, d.highlight, d.status, coalesce(d.affiliate_url, ''), d.expires_at
	FROM deals d
	JOIN products pr ON pr.id = d.product_id
	JOIN price_points p ON p.id = d.price_point_id`

func scanDeal(row pgx.CollectableRow) (d curation.Deal, err error) {
	err = row.Scan(&d.ID, &d.Marketplace, &d.Title, &d.URL, &d.EffectiveCents, &d.ShippingKnown,
		&d.Reason, &d.Highlight, &d.Status, &d.AffiliateURL, &d.ExpiresAt)
	return d, err
}

// Pending lists the suggestions waiting for a decision, oldest first.
func (s *Store) Pending(ctx context.Context, now time.Time) ([]curation.Deal, error) {
	rows, err := s.pool.Query(ctx, selectDeal+` WHERE d.status = 'pending' AND d.expires_at > $1 ORDER BY d.id`, now)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanDeal)
}

// Get returns one deal or curation.ErrNotFound.
func (s *Store) Get(ctx context.Context, id int64) (curation.Deal, error) {
	rows, err := s.pool.Query(ctx, selectDeal+` WHERE d.id = $1`, id)
	if err != nil {
		return curation.Deal{}, err
	}
	d, err := pgx.CollectExactlyOneRow(rows, scanDeal)
	if errors.Is(err, pgx.ErrNoRows) {
		return curation.Deal{}, curation.ErrNotFound
	}
	return d, err
}

// Approve, Reject and MarkPublished change the status only when the current
// one allows it. The check and the change are one statement, so a repeated or
// simultaneous call cannot decide twice. They report whether anything changed.

func (s *Store) Approve(ctx context.Context, id int64, link string, now time.Time) (bool, error) {
	return s.change(ctx, `UPDATE deals SET status = 'approved', affiliate_url = $3, decided_at = $2
		WHERE id = $1 AND status = 'pending' AND expires_at > $2`, id, now, link)
}

func (s *Store) Reject(ctx context.Context, id int64, now time.Time) (bool, error) {
	return s.change(ctx, `UPDATE deals SET status = 'rejected', decided_at = $2
		WHERE id = $1 AND status = 'pending' AND expires_at > $2`, id, now)
}

func (s *Store) MarkPublished(ctx context.Context, id int64, now time.Time) (bool, error) {
	return s.change(ctx, `UPDATE deals SET status = 'published', published_at = $2
		WHERE id = $1 AND status = 'approved'`, id, now)
}

func (s *Store) change(ctx context.Context, sql string, args ...any) (bool, error) {
	tag, err := s.pool.Exec(ctx, sql, args...)
	return tag.RowsAffected() == 1, err
}
