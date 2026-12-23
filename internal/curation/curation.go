// Package curation runs the flow: search, record, judge, wait for a person.
package curation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/jiarguello/deal-scout/internal/deal"
)

var (
	ErrNotFound   = errors.New("oferta não encontrada")
	ErrNotAllowed = errors.New("a oferta já foi decidida ou venceu")
)

// Source finds offers in one marketplace.
type Source interface {
	Search(ctx context.Context, now time.Time) ([]deal.Offer, error)
}

// Judge decides about an offer, given its past and the price of the last
// recent suggestion, if any.
type Judge func(h deal.History, lastCents *int64) deal.Assessment

// Store is what the flow needs from the database.
type Store interface {
	Record(ctx context.Context, o deal.Offer, ttl time.Duration, judge Judge) (deal.Assessment, error)
	Pending(ctx context.Context, now time.Time) ([]Deal, error)
	Get(ctx context.Context, id int64) (Deal, error)
	Approve(ctx context.Context, id int64, link string, now time.Time) (bool, error)
	Reject(ctx context.Context, id int64, now time.Time) (bool, error)
	MarkPublished(ctx context.Context, id int64, now time.Time) (bool, error)
}

// Deal is a suggestion as the person who approves sees it.
type Deal struct {
	ID             int64
	Marketplace    string
	Title          string
	URL            string
	EffectiveCents int64
	ShippingKnown  bool
	Reason         string
	Highlight      string
	Status         string
	AffiliateURL   string
	ExpiresAt      time.Time
}

// Service is the application, without any screen.
type Service struct {
	Source Source
	Store  Store
	Rules  deal.Rules
	// TTL is how long a suggestion waits before its price is considered old.
	TTL time.Duration
	Now func() time.Time
}

// Result describes what happened to one offer in a run.
type Result struct {
	Offer      deal.Offer
	Assessment deal.Assessment
	Err        error
}

// Run searches once and records every offer. A bad offer does not stop the
// others; its error is in the result.
func (s *Service) Run(ctx context.Context) ([]Result, error) {
	offers, err := s.Source.Search(ctx, s.Now())
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	results := make([]Result, 0, len(offers))
	for _, o := range offers {
		o.Title = cleanTitle(o.Title)
		r := Result{Offer: o, Err: o.Validate()}
		if r.Err == nil {
			r.Assessment, r.Err = s.Store.Record(ctx, o, s.TTL, s.judge(o))
		}
		results = append(results, r)
	}
	return results, nil
}

func (s *Service) judge(o deal.Offer) Judge {
	return func(h deal.History, lastCents *int64) deal.Assessment {
		a := deal.Assess(o, h, s.Rules)
		if a.Suggest && lastCents != nil && !deal.WorthRepeating(*lastCents, o.EffectiveCents(), s.Rules) {
			return deal.Assessment{Verdict: deal.Repeated, Reason: "já sugerida nos últimos dias, sem queda relevante"}
		}
		return a
	}
}

// Pending lists what waits for a decision.
func (s *Service) Pending(ctx context.Context) ([]Deal, error) {
	return s.Store.Pending(ctx, s.Now())
}

// Approve records the decision and returns the text to paste in the channel.
func (s *Service) Approve(ctx context.Context, id int64, link string) (string, error) {
	d, err := s.Store.Get(ctx, id)
	if err != nil {
		return "", err
	}
	if err := deal.CheckAffiliateLink(d.Marketplace, link); err != nil {
		return "", err
	}
	if err := allowed(s.Store.Approve(ctx, id, link, s.Now())); err != nil {
		return "", err
	}
	return deal.Message(d.Title, d.EffectiveCents, d.ShippingKnown, d.Highlight, link), nil
}

// Reject records that the offer should not be published.
func (s *Service) Reject(ctx context.Context, id int64) error {
	if _, err := s.Store.Get(ctx, id); err != nil {
		return err
	}
	return allowed(s.Store.Reject(ctx, id, s.Now()))
}

// MarkPublished records that an approved offer was pasted in the channel.
func (s *Service) MarkPublished(ctx context.Context, id int64) error {
	if _, err := s.Store.Get(ctx, id); err != nil {
		return err
	}
	return allowed(s.Store.MarkPublished(ctx, id, s.Now()))
}

func allowed(changed bool, err error) error {
	if err == nil && !changed {
		return ErrNotAllowed
	}
	return err
}

// cleanTitle drops control characters, which could rewrite the terminal, and
// repeated spaces. Titles come from sellers, so they are not trusted.
func cleanTitle(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.In(r, unicode.Cc, unicode.Cf):
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
