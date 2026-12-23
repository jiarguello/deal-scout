package postgres

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jiarguello/deal-scout/internal/curation"
	"github.com/jiarguello/deal-scout/internal/deal"
)

var noon = time.Date(2026, 3, 20, 15, 0, 0, 0, time.UTC) // 12:00 in São Paulo

type fakeSource struct{ offers []deal.Offer }

func (f *fakeSource) Search(_ context.Context, now time.Time) ([]deal.Offer, error) {
	out := make([]deal.Offer, len(f.offers))
	for i, o := range f.offers {
		o.CapturedAt = now
		out[i] = o
	}
	return out, nil
}

// newService gives each test its own schema in a real database.
func newService(t *testing.T) (*curation.Service, *Store, *fakeSource, *time.Time) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL is required in CI")
		}
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{"test_" + time.Now().Format("150405.000000000")}.Sanitize()
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
		pool.Close()
	})
	store := &Store{pool: pool}
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	now, source := noon, &fakeSource{}
	return &curation.Service{
		Source: source, Store: store, Rules: deal.DefaultRules(), TTL: 6 * time.Hour,
		Now: func() time.Time { return now },
	}, store, source, &now
}

func tv(price int64) deal.Offer {
	original, shipping := int64(300000), int64(0)
	return deal.Offer{Marketplace: "demo", ExternalID: "tv", Title: "TV 50", URL: "https://example.com/tv",
		PriceCents: price, OriginalCents: &original, ShippingCents: &shipping}
}

func runOne(t *testing.T, s *curation.Service, source *fakeSource, o deal.Offer) deal.Assessment {
	t.Helper()
	source.offers = []deal.Offer{o}
	results, err := s.Run(context.Background())
	if err != nil || results[0].Err != nil {
		t.Fatal(err, results)
	}
	return results[0].Assessment
}

func onlyPending(t *testing.T, s *curation.Service) curation.Deal {
	t.Helper()
	deals, err := s.Pending(context.Background())
	if err != nil || len(deals) != 1 {
		t.Fatalf("want one pending deal, got %+v, %v", deals, err)
	}
	return deals[0]
}

func TestMigrateTwice(t *testing.T) {
	_, store, _, _ := newService(t)
	if applied, err := store.Migrate(context.Background()); err != nil || len(applied) != 0 {
		t.Errorf("got %v, %v", applied, err)
	}
}

func TestHistoryTakesOverAfterSevenDays(t *testing.T) {
	s, _, source, now := newService(t)
	for day := range 7 {
		*now = noon.AddDate(0, 0, day)
		a := runOne(t, s, source, tv(200000))
		if day == 0 && a.Verdict != deal.NoHistory {
			t.Fatalf("first day: got %+v", a)
		}
		// More captures on the same day do not count as more history.
		runOne(t, s, source, tv(200000))
	}
	*now = noon.AddDate(0, 0, 7)
	if a := runOne(t, s, source, tv(200000)); a.Verdict != deal.Ordinary {
		t.Errorf("same price as always: got %+v", a)
	}
	if a := runOne(t, s, source, tv(170000)); a.Verdict != deal.LowestPrice {
		t.Errorf("new low: got %+v", a)
	}
}

func TestApprovalFlow(t *testing.T) {
	ctx := context.Background()
	s, _, source, _ := newService(t)
	runOne(t, s, source, tv(200000))
	d := onlyPending(t, s)

	if _, err := s.Approve(ctx, d.ID, "https://evil.test/x"); err == nil {
		t.Fatal("a foreign link must be refused")
	}
	if err := s.MarkPublished(ctx, d.ID); !errors.Is(err, curation.ErrNotAllowed) {
		t.Fatalf("publishing before approval: got %v", err)
	}
	if _, err := s.Approve(ctx, d.ID, "https://example.com/a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Approve(ctx, d.ID, "https://example.com/b"); !errors.Is(err, curation.ErrNotAllowed) {
		t.Errorf("second approval: got %v", err)
	}
	if err := s.Reject(ctx, d.ID); !errors.Is(err, curation.ErrNotAllowed) {
		t.Errorf("reject after approval: got %v", err)
	}
	if err := s.MarkPublished(ctx, d.ID); err != nil {
		t.Error(err)
	}
	if err := s.Reject(ctx, 999); !errors.Is(err, curation.ErrNotFound) {
		t.Errorf("unknown deal: got %v", err)
	}
	got, err := s.Store.Get(ctx, d.ID)
	if err != nil || got.Status != "published" || got.AffiliateURL != "https://example.com/a" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestSimultaneousApprovalsDecideOnce(t *testing.T) {
	s, _, source, _ := newService(t)
	runOne(t, s, source, tv(200000))
	d := onlyPending(t, s)

	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Go(func() { _, errs[i] = s.Approve(context.Background(), d.ID, "https://example.com/a") })
	}
	wg.Wait()
	approved := 0
	for _, err := range errs {
		if err == nil {
			approved++
		} else if !errors.Is(err, curation.ErrNotAllowed) {
			t.Error(err)
		}
	}
	if approved != 1 {
		t.Errorf("approved %d times", approved)
	}
}

func TestSimultaneousRunsSuggestOnce(t *testing.T) {
	s, _, source, _ := newService(t)
	source.offers = []deal.Offer{tv(200000)}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if results, err := s.Run(context.Background()); err != nil || results[0].Err != nil {
				t.Error(err, results)
			}
		})
	}
	wg.Wait()
	onlyPending(t, s)
}

func TestExpiredOfferCannotBeApproved(t *testing.T) {
	s, _, source, now := newService(t)
	runOne(t, s, source, tv(200000))
	d := onlyPending(t, s)
	*now = noon.Add(6 * time.Hour)
	if _, err := s.Approve(context.Background(), d.ID, "https://example.com/a"); !errors.Is(err, curation.ErrNotAllowed) {
		t.Errorf("got %v", err)
	}
	// Nobody decided, so it may be suggested again.
	if a := runOne(t, s, source, tv(200000)); !a.Suggest {
		t.Errorf("got %+v", a)
	}
}

func TestPriceChangeReplacesPendingOffer(t *testing.T) {
	s, _, source, _ := newService(t)
	runOne(t, s, source, tv(200000))
	old := onlyPending(t, s)

	runOne(t, s, source, tv(210000))
	current := onlyPending(t, s)
	if current.ID == old.ID || current.EffectiveCents != 210000 {
		t.Errorf("got %+v", current)
	}
	// Back to a price that is not a deal: nothing should be left to approve.
	runOne(t, s, source, tv(299000))
	if deals, err := s.Pending(context.Background()); err != nil || len(deals) != 0 {
		t.Errorf("got %+v, %v", deals, err)
	}
}

func TestRejectedOfferReturnsOnlyWithARealDrop(t *testing.T) {
	s, _, source, now := newService(t)
	runOne(t, s, source, tv(200000))
	if err := s.Reject(context.Background(), onlyPending(t, s).ID); err != nil {
		t.Fatal(err)
	}
	*now = noon.Add(24 * time.Hour)
	if a := runOne(t, s, source, tv(190001)); a.Verdict != deal.Repeated {
		t.Errorf("tiny drop: got %+v", a)
	}
	if a := runOne(t, s, source, tv(190000)); !a.Suggest {
		t.Errorf("five percent drop: got %+v", a)
	}
}

func TestBadOfferDoesNotStopTheOthers(t *testing.T) {
	s, _, source, _ := newService(t)
	bad := tv(0)
	good := tv(200000)
	good.Title = "TV\x1b[2J 50"
	source.offers = []deal.Offer{bad, good}
	results, err := s.Run(context.Background())
	if err != nil || results[0].Err == nil || results[1].Err != nil {
		t.Fatal(err, results)
	}
	if d := onlyPending(t, s); d.Title != "TV[2J 50" {
		t.Errorf("control character kept: %q", d.Title)
	}
}
