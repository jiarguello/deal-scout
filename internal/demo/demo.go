// Package demo is a fake marketplace, so the project runs without credentials.
// Names and prices are invented.
package demo

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jiarguello/deal-scout/internal/deal"
)

//go:embed products.json
var productsJSON []byte

type product struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	PriceCents    int64   `json:"price_cents"`
	OriginalCents *int64  `json:"original_cents"`
	ShippingCents *int64  `json:"shipping_cents"`
	PastCents     []int64 `json:"past_cents"` // one per day, yesterday first
}

// Source implements curation.Source.
type Source struct{}

// Search returns today's offers.
func (Source) Search(_ context.Context, now time.Time) ([]deal.Offer, error) {
	products, err := load()
	if err != nil {
		return nil, err
	}
	var offers []deal.Offer
	for _, p := range products {
		offers = append(offers, p.offer(p.PriceCents, now))
	}
	return offers, nil
}

// Past returns invented prices for the previous days.
func (Source) Past(now time.Time) ([]deal.Offer, error) {
	products, err := load()
	if err != nil {
		return nil, err
	}
	var offers []deal.Offer
	for _, p := range products {
		for i, price := range p.PastCents {
			offers = append(offers, p.offer(price, now.AddDate(0, 0, -(i+1))))
		}
	}
	return offers, nil
}

func load() ([]product, error) {
	var products []product
	if err := json.Unmarshal(productsJSON, &products); err != nil {
		return nil, fmt.Errorf("products.json: %w", err)
	}
	return products, nil
}

func (p product) offer(price int64, at time.Time) deal.Offer {
	return deal.Offer{
		Marketplace: "demo", ExternalID: p.ID, Title: p.Title, URL: "https://example.com/p/" + p.ID,
		PriceCents: price, OriginalCents: p.OriginalCents, ShippingCents: p.ShippingCents, CapturedAt: at,
	}
}
