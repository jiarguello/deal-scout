package deal

import (
	"strings"
	"testing"
	"time"
)

func cents(v int64) *int64 { return &v }

func offer(price int64, original *int64) Offer {
	return Offer{
		Marketplace: "demo", ExternalID: "1", Title: "Fone Bluetooth", URL: "https://example.com/1",
		PriceCents: price, OriginalCents: original, ShippingCents: cents(0), CapturedAt: time.Now(),
	}
}

func TestAssess(t *testing.T) {
	week := []int64{20000, 21000, 20000, 22000, 20000, 19000, 20000} // median 20000, low 19000
	flat := []int64{20000, 20000, 20000, 20000, 20000, 20000, 20000}

	tests := []struct {
		name    string
		offer   Offer
		history []int64
		suggest bool
		verdict Verdict
	}{
		{"no history, good advertised discount", offer(15000, cents(20000)), nil, true, NoHistory},
		{"no history, discount exactly at the minimum", offer(17000, cents(20000)), nil, true, NoHistory},
		{"no history, small discount", offer(19900, cents(20000)), nil, false, Ordinary},
		{"no history, no original price", offer(15000, nil), nil, false, Ordinary},
		{"six days are not enough", offer(15000, cents(20000)), week[:6], true, NoHistory},
		{"lowest price needs no original price", offer(19000, nil), week, true, LowestPrice},
		{"ten percent below the median", offer(18000, nil), []int64{17000, 20000, 20000, 20000, 20000, 20000, 20000}, true, BelowMedian},
		{"usual price with a big advertised discount", offer(20000, cents(60000)), week, false, Ordinary},
		{"a flat price is never a deal", offer(20000, cents(40000)), flat, false, Ordinary},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Assess(tt.offer, Summarize(tt.history), DefaultRules())
			if got.Suggest != tt.suggest || got.Verdict != tt.verdict {
				t.Errorf("got %+v, want suggest=%v verdict=%s", got, tt.suggest, tt.verdict)
			}
		})
	}
}

func TestAssessWarnsAboutInflatedOriginalPrice(t *testing.T) {
	h := Summarize([]int64{20000, 20000, 20000, 20000, 20000, 20000, 20000})
	if a := Assess(offer(15000, cents(24000)), h, DefaultRules()); strings.Contains(a.Reason, `"de"`) {
		t.Errorf("20%% above the highest price is tolerated, got %q", a.Reason)
	}
	if a := Assess(offer(15000, cents(24001)), h, DefaultRules()); !strings.Contains(a.Reason, `"de"`) {
		t.Errorf("want a warning, got %q", a.Reason)
	} else if strings.Contains(a.Highlight, `"de"`) {
		t.Errorf("the warning is private, got highlight %q", a.Highlight)
	}
}

func TestLimits(t *testing.T) {
	r := DefaultRules()
	r.MinPriceCents, r.MaxPriceCents = 10000, 20000

	for title, want := range map[string]Verdict{
		"Notebook (USADO)": Filtered,
		"Vestido Ousado":   NoHistory, // the term must match a whole word
	} {
		o := offer(15000, cents(30000))
		o.Title = title
		if got := Assess(o, History{}, r).Verdict; got != want {
			t.Errorf("%s: got %s, want %s", title, got, want)
		}
	}
	for _, price := range []int64{9999, 20001} {
		if got := Assess(offer(price, cents(90000)), History{}, r).Verdict; got != Filtered {
			t.Errorf("price %d: got %s, want filtered", price, got)
		}
	}
}

func TestShippingCountsInThePrice(t *testing.T) {
	o := offer(15000, cents(20000))
	o.ShippingCents = cents(5000)
	if o.EffectiveCents() != 20000 || o.AdvertisedDiscount() != 0 {
		t.Errorf("effective %d, discount %d", o.EffectiveCents(), o.AdvertisedDiscount())
	}
}

func TestSummarize(t *testing.T) {
	in := []int64{40, 10, 30, 20}
	if got := Summarize(in); got != (History{Days: 4, LowestCents: 10, HighestCents: 40, MedianCents: 25}) {
		t.Errorf("got %+v", got)
	}
	if in[0] != 40 {
		t.Error("Summarize must not reorder its input")
	}
}

func TestValidate(t *testing.T) {
	bad := map[string]func(*Offer){
		"zero price":        func(o *Offer) { o.PriceCents = 0 },
		"negative shipping": func(o *Offer) { o.ShippingCents = cents(-1) },
		"no id":             func(o *Offer) { o.ExternalID = "" },
		"javascript URL":    func(o *Offer) { o.URL = "javascript:alert(1)" },
		"no capture time":   func(o *Offer) { o.CapturedAt = time.Time{} },
	}
	for name, change := range bad {
		o := offer(100, nil)
		change(&o)
		if o.Validate() == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if err := offer(100, nil).Validate(); err != nil {
		t.Error(err)
	}
}

func TestCheckAffiliateLink(t *testing.T) {
	tests := []struct {
		marketplace, link string
		ok                bool
	}{
		{"mercado_livre", "https://meli.la/abc", true},
		{"mercado_livre", "https://MELI.LA/abc", true},
		{"mercado_livre", "http://meli.la/abc", false},
		{"mercado_livre", "https://meli.la.evil.com/abc", false},
		{"mercado_livre", "https://meli.la@evil.com/abc", false},
		{"mercado_livre", "https://s.shopee.com.br/abc", false},
		{"unknown", "https://meli.la/abc", false},
	}
	for _, tt := range tests {
		if err := CheckAffiliateLink(tt.marketplace, tt.link); (err == nil) != tt.ok {
			t.Errorf("%s %s: got %v, want ok=%v", tt.marketplace, tt.link, err, tt.ok)
		}
	}
}

func TestMessageStartsWithAdNotice(t *testing.T) {
	got := Message("Fone\nBluetooth", 17900, false, "menor preço", "https://meli.la/abc")
	if !strings.HasPrefix(got, "Publicidade") || !strings.Contains(got, "Fone Bluetooth\nR$ 179,00 + frete a conferir") {
		t.Errorf("got:\n%s", got)
	}
}

func TestMessageWithoutHistoryMakesNoClaim(t *testing.T) {
	a := Assess(offer(15000, cents(20000)), History{}, DefaultRules())
	want := "Publicidade · link de afiliado\n\nFone\nR$ 150,00\n\nhttps://meli.la/abc\n\nO preço pode mudar a qualquer momento."
	if got := Message("Fone", 15000, true, a.Highlight, "https://meli.la/abc"); got != want {
		t.Errorf("got:\n%s", got)
	}
}

func TestFormatBRL(t *testing.T) {
	for in, want := range map[int64]string{5: "R$ 0,05", 189990: "R$ 1.899,90", 123456789: "R$ 1.234.567,89", -100: "-R$ 1,00"} {
		if got := FormatBRL(in); got != want {
			t.Errorf("%d: got %s, want %s", in, got, want)
		}
	}
}
