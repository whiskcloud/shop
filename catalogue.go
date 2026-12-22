package main

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

type Price struct {
	Calculated   float64 `json:"calculated_amount"`
	Original     float64 `json:"original_amount"`
	CurrencyCode string  `json:"currency_code"`
}

type Option struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Values []struct {
		Value string `json:"value"`
	} `json:"values"`
}

type Variant struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	SKU             string  `json:"sku"`
	ManageInventory bool    `json:"manage_inventory"`
	AllowBackorder  bool    `json:"allow_backorder"`
	Inventory       float64 `json:"inventory_quantity"`
	Price           *Price  `json:"calculated_price"`
	Options         []struct {
		OptionID string `json:"option_id"`
		Value    string `json:"value"`
	} `json:"options"`
}

type Category struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Handle      string     `json:"handle"`
	Description string     `json:"description"`
	Parent      string     `json:"parent_category_id"`
	Rank        float64    `json:"rank"`
	Children    []Category `json:"category_children"`
	UpdatedAt   string     `json:"updated_at"`
}

type Collection struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Handle    string `json:"handle"`
	UpdatedAt string `json:"updated_at"`
}

type Product struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Subtitle    string         `json:"subtitle"`
	Handle      string         `json:"handle"`
	Description string         `json:"description"`
	Thumbnail   string         `json:"thumbnail"`
	Metadata    map[string]any `json:"metadata"`
	Images      []struct {
		URL string `json:"url"`
	} `json:"images"`
	Options    []Option   `json:"options"`
	Variants   []Variant  `json:"variants"`
	Categories []Category `json:"categories"`
	UpdatedAt  string     `json:"updated_at"`
}

type Address struct {
	ID                string `json:"id,omitempty"`
	AddressName       string `json:"address_name,omitempty"`
	FirstName         string `json:"first_name"`
	LastName          string `json:"last_name"`
	Company           string `json:"company,omitempty"`
	Address1          string `json:"address_1"`
	Address2          string `json:"address_2,omitempty"`
	City              string `json:"city"`
	PostalCode        string `json:"postal_code"`
	Province          string `json:"province,omitempty"`
	CountryCode       string `json:"country_code"`
	Phone             string `json:"phone,omitempty"`
	IsDefaultShipping bool   `json:"is_default_shipping,omitempty"`
}

type Line struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	ProductTitle  string   `json:"product_title"`
	ProductHandle string   `json:"product_handle"`
	VariantTitle  string   `json:"variant_title"`
	Thumbnail     string   `json:"thumbnail"`
	Quantity      int      `json:"quantity"`
	Total         float64  `json:"total"`
	Subtotal      *float64 `json:"subtotal"`
	Variant       *struct {
		Product *struct {
			Handle string `json:"handle"`
		} `json:"product"`
	} `json:"variant"`
}

type ShippingMethod struct {
	Name             string  `json:"name"`
	Amount           float64 `json:"amount"`
	ShippingOptionID string  `json:"shipping_option_id"`
}

type PaymentSession struct {
	ID         string         `json:"id"`
	ProviderID string         `json:"provider_id"`
	Status     string         `json:"status"`
	Data       map[string]any `json:"data"`
}

type Sums struct {
	ItemTotal        float64  `json:"item_total"`
	ItemSubtotal     *float64 `json:"item_subtotal"`
	ShippingTotal    float64  `json:"shipping_total"`
	ShippingSubtotal *float64 `json:"shipping_subtotal"`
	DiscountTotal    float64  `json:"discount_total"`
	TaxTotal         float64  `json:"tax_total"`
	Total            float64  `json:"total"`
}

type Cart struct {
	Sums
	ID                string           `json:"id"`
	Email             string           `json:"email"`
	CurrencyCode      string           `json:"currency_code"`
	CompletedAt       *string          `json:"completed_at"`
	Items             []Line           `json:"items"`
	ShippingAddress   *Address         `json:"shipping_address"`
	ShippingMethods   []ShippingMethod `json:"shipping_methods"`
	PaymentCollection *struct {
		ID       string           `json:"id"`
		Sessions []PaymentSession `json:"payment_sessions"`
	} `json:"payment_collection"`
}

type Order struct {
	Sums
	ID                 string           `json:"id"`
	DisplayID          int              `json:"display_id"`
	Email              string           `json:"email"`
	CustomerID         string           `json:"customer_id"`
	CreatedAt          string           `json:"created_at"`
	Status             string           `json:"status"`
	PaymentStatus      string           `json:"payment_status"`
	FulfillmentStatus  string           `json:"fulfillment_status"`
	CurrencyCode       string           `json:"currency_code"`
	Items              []Line           `json:"items"`
	ShippingAddress    *Address         `json:"shipping_address"`
	ShippingMethods    []ShippingMethod `json:"shipping_methods"`
	PaymentCollections []struct {
		Payments []PaymentSession `json:"payments"`
		Sessions []PaymentSession `json:"payment_sessions"`
	} `json:"payment_collections"`
}

type Customer struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Phone     string    `json:"phone"`
	Addresses []Address `json:"addresses"`
}

type ShippingOption struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
	Price  *Price  `json:"calculated_price"`
	Type   *struct {
		Description string `json:"description"`
	} `json:"type"`
}

func Money(amount float64, currency string) string {
	c := strings.ToUpper(currency)
	symbol := symbolFor(c)
	sign := pick(amount < 0, "-", "")
	cents := int64(math.Round(math.Abs(amount) * 100))
	whole := grouped(fmt.Sprint(cents / 100))
	return fmt.Sprintf("%s%s%s.%02d", sign, symbol, whole, cents%100)
}

func symbolFor(c string) string {
	symbol := map[string]string{"NZD": "$", "AUD": "$", "USD": "US$", "EUR": "€", "GBP": "£"}[c]
	return pick(symbol != "", symbol, c+" ")
}

func grouped(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	return grouped(digits[:len(digits)-3]) + "," + digits[len(digits)-3:]
}

type From struct {
	Amount, Original float64
	Currency         string
	Sale, Varies     bool
}

func FromPrice(variants []Variant) (From, bool) {
	prices := mapOf(filter(variants, func(v Variant) bool { return v.Price != nil }), func(v Variant) Price { return *v.Price })
	if len(prices) == 0 {
		return From{}, false
	}
	low := slices.MinFunc(prices, func(a, b Price) int { return cmp.Compare(a.Calculated, b.Calculated) })
	return From{
		Amount: low.Calculated, Original: low.Original, Currency: low.CurrencyCode, Sale: low.Calculated < low.Original,
		Varies: some(prices, func(p Price) bool { return p.Calculated != low.Calculated }),
	}, true
}

func VariantFor(variants []Variant, chosen map[string]string) (Variant, bool) {
	return find(variants, func(v Variant) bool {
		for id, value := range chosen {
			if !some(v.Options, func(o struct {
				OptionID string `json:"option_id"`
				Value    string `json:"value"`
			}) bool {
				return o.OptionID == id && o.Value == value
			}) {
				return false
			}
		}
		return true
	})
}

func InStock(v Variant) bool { return !v.ManageInventory || v.AllowBackorder || v.Inventory > 0 }

var defaultVariant = regexp.MustCompile(`(?i)^default( variant)?$`)

func VariantLabel(l Line) string {
	v := strings.TrimSpace(l.VariantTitle)
	if v == "" || v == strings.TrimSpace(pick(l.ProductTitle != "", l.ProductTitle, l.Title)) || defaultVariant.MatchString(v) {
		return ""
	}
	return v
}

func LineAmount(l Line, taxInclusive bool) float64 {
	if taxInclusive || l.Subtotal == nil {
		return l.Total
	}
	return *l.Subtotal
}

type Shown struct {
	Subtotal, Shipping, Discount, Tax, Total float64
}

func SumsFor(s Sums, taxInclusive bool) Shown {
	or := func(p *float64, d float64) float64 {
		if p == nil {
			return d
		}
		return *p
	}
	return Shown{
		Subtotal: pick(taxInclusive, s.ItemTotal, or(s.ItemSubtotal, s.ItemTotal)),
		Shipping: pick(taxInclusive, s.ShippingTotal, or(s.ShippingSubtotal, s.ShippingTotal)),
		Discount: s.DiscountTotal, Tax: s.TaxTotal, Total: s.Total,
	}
}

func AddressFrom(form url.Values, country string) (Address, []string) {
	f := func(k string) string { return strings.TrimSpace(form.Get(k)) }
	a := Address{
		FirstName: f("first_name"), LastName: f("last_name"), Company: f("company"), Address1: f("address_1"), Address2: f("address_2"),
		City: f("city"), PostalCode: f("postal_code"), Province: f("province"), CountryCode: strings.ToLower(pick(f("country_code") != "", f("country_code"), country)),
		Phone: f("phone"),
	}
	required := [][2]string{{"first_name", a.FirstName}, {"last_name", a.LastName}, {"address_1", a.Address1}, {"city", a.City}, {"postal_code", a.PostalCode}}
	missing := mapOf(filter(required, func(r [2]string) bool { return r[1] == "" }), func(r [2]string) string { return r[0] })
	if len(missing) > 0 {
		return Address{}, missing
	}
	return a, nil
}

func (a Address) Plain() Address {
	return Address{FirstName: a.FirstName, LastName: a.LastName, Company: a.Company, Address1: a.Address1, Address2: a.Address2,
		City: a.City, PostalCode: a.PostalCode, Province: a.Province, CountryCode: a.CountryCode, Phone: a.Phone}
}

var localPath = regexp.MustCompile(`^/[^/\\]`)

func SafeReturn(to, fallback string) string {
	if to == "/" || localPath.MatchString(to) {
		return to
	}
	return fallback
}

const minPassword = 10

var emailShape = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func PasswordProblem(p string) string {
	if len([]rune(p)) < minPassword {
		return fmt.Sprintf("Use at least %d characters for the password.", minPassword)
	}
	return ""
}

func RegisterProblem(email, password, first, last string) string {
	switch {
	case !emailShape.MatchString(email):
		return "Check your email address."
	case first == "" || last == "":
		return "Fill in your name."
	}
	return PasswordProblem(password)
}

func OrderStatus(o Order) string {
	switch {
	case o.Status == "canceled":
		return "Cancelled"
	case o.FulfillmentStatus == "delivered":
		return "Delivered"
	case o.FulfillmentStatus == "shipped" || o.FulfillmentStatus == "partially_shipped":
		return "Sent"
	case o.PaymentStatus == "not_paid" || o.PaymentStatus == "awaiting":
		return "Awaiting payment"
	}
	return "Being prepared"
}

func AwaitingTransfer(o Order, bank *BankAccount) bool {
	providers := slices.Concat(mapOf(o.PaymentCollections, func(c struct {
		Payments []PaymentSession `json:"payments"`
		Sessions []PaymentSession `json:"payment_sessions"`
	}) []string {
		return mapOf(slices.Concat(c.Payments, c.Sessions), func(p PaymentSession) string { return p.ProviderID })
	})...)
	return len(providers) > 0 && providers[0] == "pp_system_default" && bank != nil && o.PaymentStatus != "captured" && o.Status != "canceled"
}

func ActiveSession(c Cart) (PaymentSession, bool) {
	if c.PaymentCollection == nil {
		return PaymentSession{}, false
	}
	return find(c.PaymentCollection.Sessions, func(s PaymentSession) bool { return s.Status != "canceled" })
}

func Count(c Cart) int {
	return fold(c.Items, 0, func(n int, l Line) int { return n + l.Quantity })
}

func TopCategories(all []Category) []Category {
	top := slices.SortedStableFunc(slices.Values(filter(all, func(c Category) bool { return c.Parent == "" })), func(a, b Category) int { return cmp.Compare(a.Rank, b.Rank) })
	return top[:min(12, len(top))]
}

var shopPages = regexp.MustCompile(`^/(products|categories|collections|search|cart|checkout|account|order)(/[^/]|$)`)

func ShopAddress(p string) string {
	switch {
	case p == "/shop" || p == "/shop/":
		return "/products"
	case p == "/" || !strings.HasSuffix(p, "/"):
		return ""
	}
	trimmed := strings.TrimRight(p, "/")
	if shopPages.MatchString(trimmed) && !strings.Contains(trimmed, "//") {
		return trimmed
	}
	return ""
}

type Pager struct {
	Page, Pages int
	Prev, Next  string
}

func pagerFor(path string, q url.Values, count, page, perPage int) Pager {
	pages := max(1, (count+perPage-1)/perPage)
	at := func(n int) string { return path + withMark(atPage(q, n).Encode()) }
	return Pager{Page: page, Pages: pages, Prev: pick(page > 1, at(page-1), ""), Next: pick(page < pages, at(page+1), "")}
}

func atPage(q url.Values, n int) url.Values {
	return maps.Collect(func(yield func(string, []string) bool) {
		for _, k := range slices.Sorted(maps.Keys(q)) {
			if k != "page" && !yield(k, q[k]) {
				return
			}
		}
		if n > 1 {
			yield("page", []string{fmt.Sprint(n)})
		}
	})
}

func pageFrom(n int, err error) int {
	if err != nil || n < 1 {
		return 1
	}
	return n
}

func OptionAmount(o ShippingOption) float64 {
	if o.Price != nil {
		return o.Price.Calculated
	}
	return o.Amount
}

func AddressLabel(a Address) string {
	return strings.Join(filter([]string{a.AddressName, a.Address1, a.City}, func(s string) bool { return s != "" }), ", ")
}
