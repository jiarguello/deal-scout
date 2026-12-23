package deal

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// affiliateHosts lists, per marketplace, where an affiliate link may point.
// Anything else is refused, so a wrong paste never reaches the channel.
var affiliateHosts = map[string][]string{
	"mercado_livre": {"meli.la", "mercadolivre.com.br", "www.mercadolivre.com.br"},
	"shopee":        {"s.shopee.com.br", "shopee.com.br"},
	"demo":          {"example.com"},
}

// CheckAffiliateLink validates a link pasted by the person who approves.
func CheckAffiliateLink(marketplace, link string) error {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return fmt.Errorf("o link precisa ser um endereço https simples")
	}
	if !slices.Contains(affiliateHosts[marketplace], strings.ToLower(u.Hostname())) {
		return fmt.Errorf("o endereço %q não é aceito para %s", u.Hostname(), marketplace)
	}
	return nil
}

// Message is the text to paste in the channel. The first line identifies it as
// advertising, because an affiliate link is paid content.
func Message(title string, effectiveCents int64, shippingKnown bool, highlight, link string) string {
	price := FormatBRL(effectiveCents)
	if !shippingKnown {
		price += " + frete a conferir"
	}
	title = strings.Join(strings.Fields(title), " ")
	if highlight != "" {
		price += "\n" + highlight
	}
	return fmt.Sprintf("Publicidade · link de afiliado\n\n%s\n%s\n\n%s\n\nO preço pode mudar a qualquer momento.",
		title, price, link)
}

// FormatBRL formats cents the Brazilian way: 189990 becomes "R$ 1.899,90".
func FormatBRL(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	units := strconv.FormatInt(cents/100, 10)
	for i := len(units) - 3; i > 0; i -= 3 {
		units = units[:i] + "." + units[i:]
	}
	return fmt.Sprintf("%sR$ %s,%02d", sign, units, cents%100)
}
