package deal

import (
	"fmt"
	"strings"
	"unicode"
)

// Rules are the knobs of the curation. All percentages are whole numbers.
type Rules struct {
	MinPriceCents int64
	MaxPriceCents int64 // zero means no upper limit
	ExcludedTerms []string

	// MinHistoryDays is how many past days are needed before history decides.
	MinHistoryDays int
	// MinAdvertisedDiscount is used only while there is not enough history.
	MinAdvertisedDiscount int64
	// MinDropFromMedian is used once there is enough history.
	MinDropFromMedian int64
	// InflatedTolerance is how far the "from" price may exceed the highest
	// price seen before it is called inflated.
	InflatedTolerance int64
	// MinRepeatDrop is the drop needed to suggest a recent product again.
	MinRepeatDrop int64
}

// DefaultRules is a starting point, to be tuned with real data.
func DefaultRules() Rules {
	return Rules{
		ExcludedTerms:         []string{"usado", "recondicionado", "vitrine"},
		MinHistoryDays:        7,
		MinAdvertisedDiscount: 15,
		MinDropFromMedian:     10,
		InflatedTolerance:     20,
		MinRepeatDrop:         5,
	}
}

// Verdict says why an offer was, or was not, suggested.
type Verdict string

const (
	NoHistory   Verdict = "no_history"   // suggested on the advertised discount alone
	LowestPrice Verdict = "lowest_price" // at or below the lowest past day
	BelowMedian Verdict = "below_median" // clearly cheaper than usual
	Ordinary    Verdict = "ordinary"     // not suggested
	Filtered    Verdict = "filtered"     // not suggested: outside the user's limits
	Repeated    Verdict = "repeated"     // not suggested: decided recently
)

// Assessment is the outcome of the rules for one offer.
type Assessment struct {
	Suggest bool
	Verdict Verdict
	Reason  string // for the person who approves
	// Highlight is the claim that may go to the channel. It is empty when there
	// is no history to support one.
	Highlight string
}

// Assess decides whether an offer deserves a person's attention.
// It never approves anything: a suggestion still needs a human decision.
func Assess(o Offer, h History, r Rules) Assessment {
	if reason, ok := outsideLimits(o, r); ok {
		return Assessment{Verdict: Filtered, Reason: reason}
	}
	if h.Days < r.MinHistoryDays {
		return assessWithoutHistory(o, h, r)
	}

	price := o.EffectiveCents()
	var a Assessment
	switch {
	// A flat price is not a deal: the lowest day must also be a real low.
	case price <= h.LowestCents && price < h.MedianCents:
		a = Assessment{Suggest: true, Verdict: LowestPrice, Reason: fmt.Sprintf("menor preço em %d dias de histórico", h.Days)}
	case dropsBy(h.MedianCents, price, r.MinDropFromMedian):
		a = Assessment{Suggest: true, Verdict: BelowMedian, Reason: fmt.Sprintf("%d%% abaixo do preço mediano de %s",
			(h.MedianCents-price)*100/h.MedianCents, FormatBRL(h.MedianCents))}
	default:
		return Assessment{Verdict: Ordinary, Reason: fmt.Sprintf("preço comum: a mediana é %s", FormatBRL(h.MedianCents))}
	}
	a.Highlight = a.Reason
	if inflated(o, h, r) {
		a.Reason += `; o preço "de" anunciado está acima do histórico`
	}
	return a
}

func assessWithoutHistory(o Offer, h History, r Rules) Assessment {
	discount := o.AdvertisedDiscount()
	if discount < r.MinAdvertisedDiscount {
		return Assessment{Verdict: Ordinary, Reason: fmt.Sprintf("desconto anunciado de %d%%, abaixo do mínimo", discount)}
	}
	return Assessment{Suggest: true, Verdict: NoHistory, Reason: fmt.Sprintf("desconto anunciado de %d%%, ainda sem histórico (%d de %d dias)",
		discount, h.Days, r.MinHistoryDays)}
}

// WorthRepeating reports whether a product decided recently at lastCents may
// come back at nowCents.
func WorthRepeating(lastCents, nowCents int64, r Rules) bool {
	return dropsBy(lastCents, nowCents, r.MinRepeatDrop)
}

func dropsBy(from, to, percent int64) bool {
	return to*100 <= from*(100-percent)
}

func inflated(o Offer, h History, r Rules) bool {
	return o.OriginalCents != nil && *o.OriginalCents*100 > h.HighestCents*(100+r.InflatedTolerance)
}

func outsideLimits(o Offer, r Rules) (string, bool) {
	if o.PriceCents < r.MinPriceCents {
		return "abaixo do preço mínimo", true
	}
	if r.MaxPriceCents > 0 && o.PriceCents > r.MaxPriceCents {
		return "acima do preço máximo", true
	}
	title := normalize(o.Title)
	for _, term := range r.ExcludedTerms {
		if t := normalize(term); t != "  " && strings.Contains(title, t) {
			return fmt.Sprintf("contém o termo excluído %q", term), true
		}
	}
	return "", false
}

var unaccent = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c",
)

// normalize lowercases, drops accents and pads words with single spaces, so
// that "usado" matches "Notebook (USADO)" but not "Ousado".
func normalize(s string) string {
	words := strings.FieldsFunc(unaccent.Replace(strings.ToLower(s)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return " " + strings.Join(words, " ") + " "
}
