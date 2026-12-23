// Package deal holds the rules that decide whether an offer is worth showing.
// It does no I/O: no database, no network, no clock.
package deal

import (
	"errors"
	"net/url"
	"time"
)

// Offer is what a marketplace shows for one product at one moment.
// Money is always an integer number of cents, never a float.
type Offer struct {
	Marketplace   string
	ExternalID    string
	Title         string
	URL           string
	PriceCents    int64
	OriginalCents *int64 // advertised "from" price; nil when the store gives none
	ShippingCents *int64 // nil when unknown, which is not the same as free
	CapturedAt    time.Time
}

// Validate rejects data that would corrupt the price history.
func (o Offer) Validate() error {
	switch {
	case o.Marketplace == "" || o.ExternalID == "" || o.Title == "":
		return errors.New("offer without marketplace, id or title")
	case o.PriceCents <= 0:
		return errors.New("price must be positive")
	case o.OriginalCents != nil && *o.OriginalCents <= 0:
		return errors.New("original price must be positive")
	case o.ShippingCents != nil && *o.ShippingCents < 0:
		return errors.New("shipping cannot be negative")
	case o.CapturedAt.IsZero():
		return errors.New("offer without capture time")
	}
	u, err := url.Parse(o.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return errors.New("offer URL must be https")
	}
	return nil
}

// EffectiveCents is what the buyer pays: price plus shipping, when known.
func (o Offer) EffectiveCents() int64 {
	if o.ShippingCents == nil {
		return o.PriceCents
	}
	return o.PriceCents + *o.ShippingCents
}

// AdvertisedDiscount is the drop from the "from" price to the effective price,
// in whole percent, rounded down. It is zero when there is nothing to compare.
func (o Offer) AdvertisedDiscount() int64 {
	if o.OriginalCents == nil || *o.OriginalCents <= o.EffectiveCents() {
		return 0
	}
	return (*o.OriginalCents - o.EffectiveCents()) * 100 / *o.OriginalCents
}
