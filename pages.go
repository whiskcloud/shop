package main

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

const perPage = 24

type Grid struct {
	Products []Product
	Pager    Pager
	Empty    string
}

func pageOf(pq ProductQuery, page int) ProductQuery {
	return ProductQuery{Q: pq.Q, Category: pq.Category, Collection: pq.Collection, Limit: perPage, Offset: (page - 1) * perPage}
}

func titles(ps []Product) []string {
	return mapOf(ps[:min(6, len(ps))], func(p Product) string { return p.Title })
}

func contentAnswer(found ContentPage, layout []Block, shop string, preview bool) Answer {
	return Answer{Page: "content", Data: layout, Frame: Frame{
		FullTitle: PageTitle(found, shop), Description: found.Description, Image: AsMedia(found.Image).URL,
		Noindex: found.Noindex || preview, EverySite: found.Market == "", Head: rawHTML(found.Head), Preview: preview,
	}}
}

func isProducts(b Block) bool { return b["blockType"] == "products" }

func withProducts(b Block, products []Product) Block {
	return maps.Collect(func(yield func(string, any) bool) {
		for _, k := range slices.Sorted(maps.Keys(b)) {
			if !yield(k, b[k]) {
				return
			}
		}
		yield("products", products)
	})
}

func blockLimit(b Block) int {
	if n, ok := b["limit"].(float64); ok && n >= 1 {
		return min(24, int(n))
	}
	return 8
}

func blockSource(b Block) (string, string) {
	handle := str(b["handle"])
	switch {
	case b["show"] == "collection" && handle != "":
		return "collection", handle
	case b["show"] == "category" && handle != "":
		return "category", handle
	}
	return "", ""
}

func homeAnswer(heading, path string, m Menus, g Grid, shop string) Answer {
	atList := path != "/"
	desc := pick(atList && strings.TrimSpace(m.ProductsDescription) != "", strings.TrimSpace(m.ProductsDescription), ListDescription("Shop online", titles(g.Products), shop))
	return Answer{Page: "products", Data: map[string]any{"Heading": pick(heading != "", heading, shop), "Grid": g}, Frame: Frame{
		Title: heading, FullTitle: pick(atList, strings.TrimSpace(m.ProductsTitle), ""), Description: desc, EverySite: !atList,
	}}
}

type ProductView struct {
	Product   Product
	Story     []Block
	Chosen    map[string]string
	Variant   *Variant
	Available bool
	From      *From
	PriceInc  float64
	FewLeft   int
	Added     bool
	Failed    string
	Return    string
}

func chosenOptions(options []Option, q url.Values) map[string]string {
	return maps.Collect(func(yield func(string, string) bool) {
		for _, o := range options {
			asked := q.Get("option_" + o.ID)
			if !yield(o.ID, pick(asked != "", asked, firstValue(o))) {
				return
			}
		}
	})
}

func firstValue(o Option) string {
	if len(o.Values) > 0 {
		return o.Values[0].Value
	}
	return ""
}

func variantOf(variants []Variant, chosen map[string]string) *Variant {
	if len(variants) == 1 {
		return &variants[0]
	}
	if found, ok := VariantFor(variants, chosen); ok {
		return &found
	}
	return nil
}

func skuOf(v *Variant) string {
	if v == nil {
		return ""
	}
	return v.SKU
}

type variantShown struct {
	available bool
	priceInc  float64
	fewLeft   int
}

func showing(variant *Variant, m Market) variantShown {
	if variant == nil {
		return variantShown{}
	}
	available := InStock(*variant)
	few := available && variant.ManageInventory && !variant.AllowBackorder && variant.Inventory <= 5
	return variantShown{available: available, priceInc: priceWithTax(variant.Price, m), fewLeft: pick(few, int(variant.Inventory), 0)}
}

func priceWithTax(p *Price, m Market) float64 {
	if p == nil || m.TaxInclusive {
		return 0
	}
	return WithTax(p.Calculated, m)
}

func fromOf(variants []Variant) *From {
	if from, ok := FromPrice(variants); ok {
		return &from
	}
	return nil
}

func productCrumbs(p Product) []Crumb {
	return []Crumb{shelfCrumb(p), {p.Title, "/products/" + p.Handle}}
}

func shelfCrumb(p Product) Crumb {
	if len(p.Categories) > 0 {
		return Crumb{p.Categories[0].Name, "/categories/" + p.Categories[0].Handle}
	}
	return Crumb{"Products", "/products"}
}

func productDescription(story string, p Product) string {
	if own := strings.TrimSpace(story); own != "" {
		return own
	}
	return truncate(pick(p.Subtitle != "", p.Subtitle, p.Description), 160)
}

func canonicalProduct(origin, canonical string) string {
	if c := strings.TrimSpace(canonical); c != "" {
		return origin + "/products/" + pathEscape(c)
	}
	return ""
}

func productImage(p Product) string {
	if len(p.Images) > 0 {
		return p.Images[0].URL
	}
	return p.Thumbnail
}

func productView(p Product, story []Block, chosen map[string]string, variant *Variant, m Market, q url.Values, path, rawQuery string) ProductView {
	shown := showing(variant, m)
	return ProductView{Product: p, Story: story, Chosen: chosen, Variant: variant, Available: shown.available, From: fromOf(p.Variants),
		PriceInc: shown.priceInc, FewLeft: shown.fewLeft, Added: q.Get("added") == "1", Failed: q.Get("error"), Return: path + withMark(rawQuery)}
}

func productAnswer(view ProductView, story ProductPage, origin string, preview bool, ld map[string]any) Answer {
	p := view.Product
	return Answer{Page: "product", Data: view, Frame: Frame{
		Title: p.Title, FullTitle: strings.TrimSpace(story.SearchTitle), Canonical: canonicalProduct(origin, story.Canonical),
		Description: productDescription(story.Description, p), Image: productImage(p), Noindex: preview, Preview: preview, Type: "product",
		LD: []any{ld}, Crumbs: productCrumbs(p),
	}}
}

func lastPart(path string) (string, bool) {
	parts := filter(strings.Split(path, "/"), func(s string) bool { return s != "" })
	if len(parts) == 0 {
		return "", false
	}
	return parts[len(parts)-1], true
}

func categoryAnswer(c Category, g Grid, m Menus, shop string) Answer {
	own, _ := find(m.Categories, func(x struct {
		Handle      string `json:"handle"`
		SearchTitle string `json:"searchTitle"`
		Description string `json:"description"`
	}) bool {
		return x.Handle == c.Handle
	})
	return Answer{Page: "category", Data: map[string]any{"Category": c, "Grid": g}, Frame: Frame{
		Title: c.Name, FullTitle: strings.TrimSpace(own.SearchTitle), Description: categoryDescription(own.Description, c, g, shop), Crumbs: []Crumb{{c.Name, "/categories/" + c.Handle}},
	}}
}

func categoryDescription(own string, c Category, g Grid, shop string) string {
	if d := strings.TrimSpace(own); d != "" {
		return d
	}
	return pick(c.Description != "", c.Description, ListDescription(c.Name, titles(g.Products), shop))
}

func collectionAnswer(c Collection, g Grid, shop string) Answer {
	return Answer{Page: "collection", Data: map[string]any{"Collection": c, "Grid": g}, Frame: Frame{
		Title: c.Title, Description: c.Title + " at " + shop + ".", Crumbs: []Crumb{{c.Title, "/collections/" + c.Handle}},
	}}
}

func searchAnswer(q string, g Grid) Answer {
	return Answer{Page: "search", Data: map[string]any{"Q": q, "Grid": g}, Frame: Frame{Title: pick(q != "", "Search: "+q, "Search"), Noindex: true}}
}

func cartAnswer(c Cart, failed string) Answer {
	return Answer{Page: "cart", Data: map[string]any{"Cart": c, "Failed": failed}, Frame: Frame{Title: "Cart", Noindex: true}}
}

type CheckoutView struct {
	Cart         Cart
	Customer     *Customer
	Failed       string
	DetailsDone  bool
	Options      []ShippingOption
	ChosenOption string
	DeliveryDone bool
	Methods      []PaymentMethod
	Session      *PaymentSession
	Paying       string
	StripeKey    string
	StripeReturn string
	Prefill      *Address
	Saved        []Address
	SavedChosen  string
}

func checkoutView(c Cart, me Customer, signedIn bool, shop Storefront, origin string, q url.Values) CheckoutView {
	editing := q.Get("edit")
	saved := savedOf(me, signedIn)
	detailsDone := c.Email != "" && c.ShippingAddress != nil && c.ShippingAddress.Address1 != "" && editing != "details"
	option := chosenOption(c)
	deliveryDone := detailsDone && option != "" && editing != "delivery"
	session := sessionShown(c, deliveryDone)
	paying := payingWith(session, q.Get("pay"))
	prefill, savedChosen := prefillOf(c, saved)
	return CheckoutView{
		Cart: c, Customer: customerOf(me, signedIn), Failed: q.Get("error"), DetailsDone: detailsDone, ChosenOption: option, DeliveryDone: deliveryDone,
		Methods: PaymentMethods(shop), Session: session, Paying: paying, StripeKey: stripeKeyFor(paying, session, shop),
		StripeReturn: origin + "/checkout/return/stripe", Prefill: prefill, Saved: saved, SavedChosen: savedChosen,
	}
}

func withOptions(v CheckoutView, options []ShippingOption) CheckoutView {
	return CheckoutView{
		Cart: v.Cart, Customer: v.Customer, Failed: v.Failed, DetailsDone: v.DetailsDone, Options: options, ChosenOption: v.ChosenOption,
		DeliveryDone: v.DeliveryDone, Methods: v.Methods, Session: v.Session, Paying: v.Paying, StripeKey: v.StripeKey,
		StripeReturn: v.StripeReturn, Prefill: v.Prefill, Saved: v.Saved, SavedChosen: v.SavedChosen,
	}
}

func customerOf(me Customer, signedIn bool) *Customer {
	if signedIn {
		return &me
	}
	return nil
}

func savedOf(me Customer, signedIn bool) []Address {
	if signedIn {
		return me.Addresses
	}
	return nil
}

func chosenOption(c Cart) string {
	if len(c.ShippingMethods) > 0 {
		return c.ShippingMethods[0].ShippingOptionID
	}
	return ""
}

func sessionShown(c Cart, deliveryDone bool) *PaymentSession {
	if s, ok := ActiveSession(c); ok && deliveryDone {
		return &s
	}
	return nil
}

func payingWith(s *PaymentSession, pay string) string {
	if s != nil && pay == "1" && (s.ProviderID == "pp_stripe_stripe" || s.ProviderID == "pp_paypal_paypal") {
		return s.ProviderID
	}
	return ""
}

func stripeKeyFor(paying string, s *PaymentSession, shop Storefront) string {
	if paying == "" {
		return ""
	}
	return PublishableFor(s.Data["livemode"], shop.StripeKey, shop.StripeTestKey)
}

func prefillOf(c Cart, saved []Address) (*Address, string) {
	switch {
	case c.ShippingAddress != nil && c.ShippingAddress.Address1 != "":
		return c.ShippingAddress, ""
	case len(saved) > 0:
		chosen := preferred(saved)
		return chosen, chosen.ID
	}
	return nil, ""
}

func preferred(saved []Address) *Address {
	if chosen, ok := find(saved, func(a Address) bool { return a.IsDefaultShipping }); ok {
		return &chosen
	}
	return &saved[0]
}

type AccountView struct {
	Customer    *Customer
	Orders      []Order
	Failed      string
	Return      string
	Step        string
	Email       string
	FirstName   string
	LastName    string
	Editing     string
	EditAddress *Address
	MinPassword int
}

func accountView(q url.Values, me Customer, signedIn bool, orders []Order) AccountView {
	step := q.Get("step")
	editing := q.Get("address")
	return AccountView{Customer: customerOf(me, signedIn), Orders: orders, Failed: q.Get("error"), Return: SafeReturn(q.Get("return"), "/account"),
		Step: pick(step != "", step, "email"), Email: q.Get("email"), FirstName: q.Get("first_name"), LastName: q.Get("last_name"),
		Editing: editing, EditAddress: editedAddress(me, signedIn, editing), MinPassword: minPassword}
}

func editedAddress(me Customer, signedIn bool, id string) *Address {
	if a, ok := find(savedOf(me, signedIn), func(a Address) bool { return a.ID == id }); ok {
		return &a
	}
	return nil
}

func accountAnswer(view AccountView) Answer {
	return Answer{Page: "account", Data: view, Frame: Frame{Title: "Account", Noindex: true}}
}

func passwordAnswer(q url.Values) Answer {
	return Answer{Page: "password", Data: map[string]any{"Token": q.Get("token"), "Email": q.Get("email"), "Failed": q.Get("error"), "Sent": q.Get("sent") != "", "MinPassword": minPassword},
		Frame: Frame{Title: "Password", Noindex: true}}
}

func orderAnswer(page string, o Order) Answer {
	return Answer{Page: page, Data: o, Frame: Frame{Title: fmt.Sprintf("Order %d", o.DisplayID), Noindex: true}}
}

func found302(to string) Answer { return Answer{Status: http.StatusFound, Location: to} }

func ShopSitemap(site []ContentPage, products, cats, cols []map[string]any) []SitemapEntry {
	home := pick(some(site, func(p ContentPage) bool { return p.Path == "/" }), nil, []SitemapEntry{{Path: "/"}})
	pages := mapOf(site, func(p ContentPage) SitemapEntry { return SitemapEntry{Path: p.Path, Updated: p.UpdatedAt} })
	latest := slices.Max(slices.Concat([]string{""}, mapOf(products, func(p map[string]any) string { return str(p["updated_at"]) })))
	each := func(prefix string, list []map[string]any) []SitemapEntry {
		return mapOf(list, func(m map[string]any) SitemapEntry {
			return SitemapEntry{Path: prefix + str(m["handle"]), Updated: str(m["updated_at"])}
		})
	}
	return slices.Concat(home, pages, []SitemapEntry{{Path: "/products", Updated: latest}}, each("/categories/", cats), each("/collections/", cols), each("/products/", products))
}
