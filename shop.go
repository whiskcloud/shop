package main

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
)

const (
	storefrontHeader = "x-whisk-storefront"
	shopAppHeader    = "x-whisk-shop-app"
)

type Market struct {
	Key          string  `json:"key"`
	Country      string  `json:"country"`
	Currency     string  `json:"currency"`
	Name         string  `json:"name"`
	Locale       string  `json:"locale"`
	TimeZone     string  `json:"timeZone"`
	TaxRate      float64 `json:"taxRate"`
	TaxName      string  `json:"taxName"`
	TaxInclusive bool    `json:"taxInclusive"`
	Host         string  `json:"host"`
}

type BankAccount struct {
	AccountName   string `json:"accountName"`
	AccountNumber string `json:"accountNumber"`
}

type Alternate struct {
	Hreflang string `json:"hreflang"`
	Origin   string `json:"origin"`
}

type Storefront struct {
	API            string       `json:"api"`
	CMS            string       `json:"cms"`
	PublishableKey string       `json:"publishableKey"`
	RegionID       string       `json:"regionId"`
	Currency       string       `json:"currency"`
	Name           string       `json:"name"`
	Bank           *BankAccount `json:"bank"`
	StripeKey      string       `json:"stripeKey"`
	StripeTestKey  string       `json:"stripeTestKey"`
	PaypalClientID string       `json:"paypalClientId"`
	Providers      []string     `json:"providers"`
	Open           *bool        `json:"open"`
	Market         Market       `json:"market"`
	Alternates     []Alternate  `json:"alternates"`
	App            string       `json:"app"`
}

func (s Storefront) Closed() bool { return s.Open != nil && !*s.Open }

var base64url = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func contextOf(raw []byte) (Storefront, bool) {
	var probe map[string]json.RawMessage
	if json.Unmarshal(raw, &probe) != nil {
		return Storefront{}, false
	}
	isString := func(k string) bool {
		var s string
		return json.Unmarshal(probe[k], &s) == nil && probe[k] != nil
	}
	var market struct {
		Key *string `json:"key"`
	}
	if !isString("api") || !isString("publishableKey") || !isString("regionId") || !isString("currency") ||
		json.Unmarshal(probe["market"], &market) != nil || market.Key == nil {
		return Storefront{}, false
	}
	var s Storefront
	if json.Unmarshal(raw, &s) != nil {
		return Storefront{}, false
	}
	return s, true
}

func StorefrontFrom(header string) (Storefront, bool) {
	if !base64url.MatchString(header) {
		return Storefront{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(header, "="))
	if err != nil {
		return Storefront{}, false
	}
	return contextOf(raw)
}

func EngineContext(body []byte, engine, app string) (Storefront, bool) {
	s, ok := contextOf(body)
	if !ok {
		return Storefront{}, false
	}
	s.API = strings.TrimRight(engine, "/")
	s.App = app
	return s, true
}

type PaymentMethod struct {
	ID    string
	Label string
	Kind  string
}

type offered struct {
	on bool
	m  PaymentMethod
}

func PaymentMethods(s Storefront) []PaymentMethod {
	has := func(id string) bool { return some(s.Providers, func(p string) bool { return p == id }) }
	all := []offered{
		{has("pp_stripe_stripe") && (s.StripeKey != "" || s.StripeTestKey != ""), PaymentMethod{"pp_stripe_stripe", "Card, Apple Pay, Google Pay or Afterpay", "stripe"}},
		{has("pp_windcave_windcave"), PaymentMethod{"pp_windcave_windcave", "Credit or debit card", "windcave"}},
		{has("pp_paypal_paypal") && s.PaypalClientID != "", PaymentMethod{"pp_paypal_paypal", "PayPal", "paypal"}},
		{has("pp_system_default") && s.Bank != nil, PaymentMethod{"pp_system_default", "Bank transfer", "bank_transfer"}},
	}
	return mapOf(filter(all, func(o offered) bool { return o.on }), func(o offered) PaymentMethod { return o.m })
}

func PublishableFor(livemode any, keys ...string) string {
	set := filter(keys, func(k string) bool { return k != "" })
	want := map[any]string{true: "pk_live_", false: "pk_test_"}[livemode]
	if k, ok := find(set, func(k string) bool { return want != "" && strings.HasPrefix(k, want) }); ok {
		return k
	}
	if len(set) > 0 {
		return set[0]
	}
	return ""
}
