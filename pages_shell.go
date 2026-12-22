//purity:shell

package main

import (
	"net/http"
	"strings"
)

func (v Visitor) grid(pq ProductQuery, empty string) (Grid, error) {
	page := PageNumber(v.URL.Query())
	list, count, err := v.API.Products(v.Ctx, pageOf(pq, page))
	return Grid{Products: list, Pager: PagerFor(v.URL, count, page, perPage), Empty: empty}, err
}

func ContentPageAt(v Visitor) (Answer, error) {
	p := v.URL.Path
	found, ok, err := v.Content.PageAt(v.Ctx, v.Ask, p)
	if err != nil {
		return Answer{}, err
	}
	bareHome := !ok && p == "/"
	if bareHome {
		return ShopHome(v, "")
	}
	if !ok {
		return v.otherPage(p), nil
	}
	return contentAnswer(found, v.resolve(found.Layout), v.Shop.Name, v.Ask.Preview), nil
}

func (v Visitor) otherPage(p string) Answer {
	other, has := OtherForm(p)
	if has {
		there, ok, _ := v.Content.PageAt(v.Ctx, v.Ask, other)
		if ok {
			return Answer{Status: http.StatusMovedPermanently, Location: there.Path + withMark(v.URL.RawQuery)}
		}
	}
	return notFound()
}

func (v Visitor) resolve(layout []Block) []Block {
	return mapOf(layout, func(b Block) Block {
		listing := isProducts(b)
		if !listing {
			return b
		}
		return withProducts(b, v.productsBlock(b))
	})
}

func (v Visitor) productsBlock(b Block) []Product {
	pq, err := v.blockQuery(b)
	if err != nil {
		return nil
	}
	if pq == nil {
		return nil
	}
	list, _, err := v.API.Products(v.Ctx, *pq)
	if err != nil {
		return nil
	}
	return list
}

func (v Visitor) blockQuery(b Block) (*ProductQuery, error) {
	limit := blockLimit(b)
	source, handle := blockSource(b)
	switch source {
	case "collection":
		c, ok, err := v.API.CollectionByHandle(v.Ctx, handle)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, nil
		}
		return &ProductQuery{Limit: limit, Collection: c.ID}, nil
	case "category":
		c, ok, err := v.API.CategoryByHandle(v.Ctx, handle)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, nil
		}
		return &ProductQuery{Limit: limit, Category: c.ID}, nil
	}
	return &ProductQuery{Limit: limit}, nil
}

func ShopHome(v Visitor, heading string) (Answer, error) {
	g, err := v.grid(ProductQuery{}, "No products yet.")
	if err != nil {
		return Answer{}, err
	}
	return homeAnswer(heading, v.URL.Path, v.Content.Menus(v.Ctx, v.Ask), g, v.Shop.Name), nil
}

func ProductPageAt(v Visitor, handle string) (Answer, error) {
	p, ok, err := v.API.Product(v.Ctx, handle)
	if err != nil {
		return Answer{}, err
	}
	if !ok {
		return notFound(), nil
	}
	story, _, _ := v.Content.ProductPage(v.Ctx, v.Ask, handle)
	q := v.URL.Query()
	chosen := chosenOptions(p.Options, q)
	variant := variantOf(p.Variants, chosen)
	view := productView(p, v.resolve(story.Layout), chosen, variant, v.Shop.Market, q, v.URL.Path, v.URL.RawQuery)
	ld := ProductLD(p, v.Origin, v.Shop.Name, v.Shop.Market, skuOf(variant))
	return productAnswer(view, story, v.Origin, v.Ask.Preview, ld), nil
}

func CategoryPage(v Visitor, path string) (Answer, error) {
	last, named := lastPart(path)
	if !named {
		return notFound(), nil
	}
	c, ok, err := v.API.CategoryByHandle(v.Ctx, last)
	if err != nil {
		return Answer{}, err
	}
	if !ok {
		return notFound(), nil
	}
	g, err := v.grid(ProductQuery{Category: c.ID}, "Nothing here yet.")
	if err != nil {
		return Answer{}, err
	}
	return categoryAnswer(c, g, v.Content.Menus(v.Ctx, v.Ask), v.Shop.Name), nil
}

func CollectionPage(v Visitor, handle string) (Answer, error) {
	c, ok, err := v.API.CollectionByHandle(v.Ctx, handle)
	if err != nil {
		return Answer{}, err
	}
	if !ok {
		return notFound(), nil
	}
	g, err := v.grid(ProductQuery{Collection: c.ID}, "Nothing here yet.")
	if err != nil {
		return Answer{}, err
	}
	return collectionAnswer(c, g, v.Shop.Name), nil
}

func SearchPage(v Visitor) (Answer, error) {
	q := truncate(strings.TrimSpace(v.Q("q")), 100)
	blank := q == ""
	if blank {
		return searchAnswer(q, Grid{Empty: "Type what you're looking for.", Pager: Pager{Page: 1, Pages: 1}}), nil
	}
	g, err := v.grid(ProductQuery{Q: q}, "Nothing matches that.")
	if err != nil {
		return Answer{}, err
	}
	return searchAnswer(q, g), nil
}

func CartPage(v Visitor) (Answer, error) {
	c, _, err := v.API.Cart(v.Ctx, v.Cart)
	if err != nil {
		return Answer{}, err
	}
	return cartAnswer(c, v.Q("error")), nil
}

func CheckoutPage(v Visitor) (Answer, error) {
	closed := v.Shop.Closed()
	if closed {
		return redirect("/cart"), nil
	}
	c, ok, err := v.API.Cart(v.Ctx, v.Cart)
	if err != nil {
		return Answer{}, err
	}
	empty := !ok || len(c.Items) == 0
	if empty {
		return redirect("/cart"), nil
	}
	me, signedIn, err := v.API.Me(v.Ctx)
	if err != nil {
		return Answer{}, err
	}
	view := checkoutView(c, me, signedIn, v.Shop, v.Origin, v.URL.Query())
	full, err := v.delivery(view)
	if err != nil {
		return Answer{}, err
	}
	return Answer{Page: "checkout", Data: full, Frame: Frame{Title: "Checkout", Noindex: true}}, nil
}

func (v Visitor) delivery(view CheckoutView) (CheckoutView, error) {
	if !view.DetailsDone {
		return view, nil
	}
	options, err := v.API.ShippingOptions(v.Ctx, view.Cart.ID)
	if err != nil {
		return CheckoutView{}, err
	}
	return withOptions(view, options), nil
}

func AccountPage(v Visitor) (Answer, error) {
	me, signedIn, err := v.API.Me(v.Ctx)
	if err != nil {
		return Answer{}, err
	}
	orders, err := v.myOrders(signedIn)
	if err != nil {
		return Answer{}, err
	}
	return accountAnswer(accountView(v.URL.Query(), me, signedIn, orders)), nil
}

func (v Visitor) myOrders(signedIn bool) ([]Order, error) {
	if !signedIn {
		return nil, nil
	}
	return v.API.MyOrders(v.Ctx, 20)
}

func PasswordPage(v Visitor) (Answer, error) {
	return passwordAnswer(v.URL.Query()), nil
}

func MyOrderPage(v Visitor, id string) (Answer, error) {
	me, signedIn, err := v.API.Me(v.Ctx)
	if err != nil {
		return Answer{}, err
	}
	if !signedIn {
		return found302("/account?return=" + queryEscape(v.URL.Path)), nil
	}
	o, ok, err := v.API.Order(v.Ctx, id)
	if err != nil {
		return Answer{}, err
	}
	mine := ok && o.CustomerID == me.ID
	if !mine {
		return notFound(), nil
	}
	return orderAnswer("my-order", o), nil
}

func OrderPage(v Visitor, id string) (Answer, error) {
	o, ok, err := v.API.Order(v.Ctx, id)
	if err != nil {
		return Answer{}, err
	}
	if !ok {
		return notFound(), nil
	}
	return orderAnswer("order", o), nil
}

func StripeReturn(v Visitor) (Answer, error) {
	cartless := v.Cart == ""
	if cartless {
		return found302("/account"), nil
	}
	failed := v.Q("redirect_status") == "failed"
	if failed {
		return found302("/checkout?pay=1&error=" + queryEscape("Your payment didn't go through. Try again or pay another way.")), nil
	}
	return v.complete("/checkout?pay=1", http.StatusFound)
}

func WindcaveReturn(v Visitor) (Answer, error) {
	cartless := v.Cart == ""
	if cartless {
		return found302("/account"), nil
	}
	result := v.Q("result")
	switch result {
	case "approved":
		return v.complete("/checkout", http.StatusFound)
	case "cancelled":
		return found302("/checkout?error=" + queryEscape("Payment cancelled.")), nil
	}
	return found302("/checkout?error=" + queryEscape("Your card was declined. Try again or pay another way.")), nil
}

func (v Visitor) complete(back string, status int) (Answer, error) {
	o, why, err := v.API.Complete(v.Ctx, v.Cart)
	if err != nil {
		return Answer{}, err
	}
	declined := why != ""
	if declined {
		return Answer{Status: status, Location: with(back, "error", why)}, nil
	}
	return Answer{Status: status, Location: "/order/" + pathEscape(o.ID), Cookies: []*http.Cookie{dropCart()}}, nil
}

func SitemapPage(v Visitor) (Answer, error) {
	const most = 50_000
	site, err := v.Content.Listed(v.Ctx, v.Ask)
	if err != nil {
		return Answer{}, err
	}
	products, err := v.API.Every(v.Ctx, "/store/products", "products", "handle,updated_at", most)
	if err != nil {
		return Answer{}, err
	}
	cats, err := v.API.Every(v.Ctx, "/store/product-categories", "product_categories", "handle,updated_at", most)
	if err != nil {
		return Answer{}, err
	}
	cols, err := v.API.Every(v.Ctx, "/store/collections", "collections", "handle,updated_at", most)
	if err != nil {
		return Answer{}, err
	}
	entries := ShopSitemap(site, products, cats, cols)
	return Answer{Status: http.StatusOK, Data: SitemapXML(v.Origin, entries[:min(most, len(entries))])}, nil
}
