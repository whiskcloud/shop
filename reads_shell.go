//purity:shell

package main

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
)

func (a *API) Products(ctx context.Context, pq ProductQuery) ([]Product, int, error) {
	var out struct {
		Products []Product `json:"products"`
		Count    int       `json:"count"`
	}
	err := a.Get(ctx, "/store/products"+Query("region_id", a.shop.RegionID, "fields", cardFields, "q", pq.Q, "category_id", pq.Category,
		"collection_id", pq.Collection, "limit", pick(pq.Limit > 0, pq.Limit, 24), "offset", pq.Offset, "order", "-created_at"), &out)
	return out.Products, out.Count, err
}

func (a *API) Product(ctx context.Context, handle string) (Product, bool, error) {
	var out struct {
		Products []Product `json:"products"`
	}
	if err := a.Get(ctx, "/store/products"+Query("handle", handle, "region_id", a.shop.RegionID, "fields", productFields, "limit", 1), &out); err != nil {
		return Product{}, false, err
	}
	found, ok := find(out.Products, anyDoc[Product])
	return found, ok, nil
}

func (a *API) Categories(ctx context.Context) ([]Category, error) {
	var out struct {
		Categories []Category `json:"product_categories"`
	}
	err := a.Get(ctx, "/store/product-categories"+Query("fields", "id,name,handle,parent_category_id,rank", "limit", 200), &out)
	return out.Categories, err
}

func (a *API) CategoryByHandle(ctx context.Context, handle string) (Category, bool, error) {
	var out struct {
		Categories []Category `json:"product_categories"`
	}
	if err := a.Get(ctx, "/store/product-categories"+Query("handle", handle, "fields", "id,name,handle,description,*category_children", "limit", 1), &out); err != nil {
		return Category{}, false, err
	}
	found, ok := find(out.Categories, anyDoc[Category])
	return found, ok, nil
}

func (a *API) CollectionByHandle(ctx context.Context, handle string) (Collection, bool, error) {
	var out struct {
		Collections []Collection `json:"collections"`
	}
	if err := a.Get(ctx, "/store/collections"+Query("handle", handle, "limit", 1), &out); err != nil {
		return Collection{}, false, err
	}
	found, ok := find(out.Collections, anyDoc[Collection])
	return found, ok, nil
}

func (a *API) Cart(ctx context.Context, id string) (Cart, bool, error) {
	unnamed := id == ""
	if unnamed {
		return Cart{}, false, nil
	}
	var out struct {
		Cart Cart `json:"cart"`
	}
	err := a.Get(ctx, "/store/carts/"+url.PathEscape(id)+Query("fields", cartFields), &out)
	return cartRead(out.Cart, err)
}

func (a *API) NewCart(ctx context.Context) (Cart, error) {
	var out struct {
		Cart Cart `json:"cart"`
	}
	err := a.Post(ctx, "/store/carts", map[string]any{"region_id": a.shop.RegionID}, "", &out)
	return out.Cart, err
}

func (a *API) AddLine(ctx context.Context, cart, variant string, quantity int) error {
	return a.Post(ctx, "/store/carts/"+url.PathEscape(cart)+"/line-items", map[string]any{"variant_id": variant, "quantity": quantity}, "", nil)
}

func (a *API) UpdateLine(ctx context.Context, cart, line string, quantity int) error {
	p := "/store/carts/" + url.PathEscape(cart) + "/line-items/" + url.PathEscape(line)
	stays := quantity > 0
	if stays {
		return a.Post(ctx, p, map[string]any{"quantity": quantity}, "", nil)
	}
	return a.Delete(ctx, p)
}

func (a *API) Me(ctx context.Context) (Customer, bool, error) {
	var out struct {
		Customer Customer `json:"customer"`
	}
	err := a.Get(ctx, "/store/customers/me"+Query("fields", "*addresses"), &out)
	return customerRead(out.Customer, err)
}

func (a *API) MyOrders(ctx context.Context, limit int) ([]Order, error) {
	var out struct {
		Orders []Order `json:"orders"`
	}
	err := a.Get(ctx, "/store/orders"+Query("limit", limit, "offset", 0, "order", "-created_at",
		"fields", "id,display_id,created_at,total,currency_code,status,fulfillment_status,payment_status,*items"), &out)
	return out.Orders, err
}

func (a *API) Order(ctx context.Context, id string) (Order, bool, error) {
	var out struct {
		Order Order `json:"order"`
	}
	err := a.Get(ctx, "/store/orders/"+url.PathEscape(id)+Query("fields", orderFields), &out)
	return orderRead(out.Order, err)
}

func (a *API) ClaimCart(ctx context.Context, cart string) {
	named := cart != ""
	if named {
		_ = a.Post(ctx, "/store/carts/"+url.PathEscape(cart)+"/customer", nil, "", nil)
	}
}

func (a *API) ShippingOptions(ctx context.Context, cart string) ([]ShippingOption, error) {
	var out struct {
		Options []ShippingOption `json:"shipping_options"`
	}
	err := a.Get(ctx, "/store/shipping-options"+Query("cart_id", cart), &out)
	return out.Options, err
}

func (a *API) StartPayment(ctx context.Context, c Cart, provider string) (PaymentSession, error) {
	collection, err := a.paymentCollection(ctx, c)
	if err != nil {
		return PaymentSession{}, err
	}
	var out struct {
		Collection struct {
			Sessions []PaymentSession `json:"payment_sessions"`
		} `json:"payment_collection"`
	}
	if err := a.Post(ctx, "/store/payment-collections/"+url.PathEscape(collection)+"/payment-sessions", map[string]any{"provider_id": provider}, "", &out); err != nil {
		return PaymentSession{}, err
	}
	s, _ := find(out.Collection.Sessions, func(s PaymentSession) bool { return s.ProviderID == provider })
	return s, nil
}

func (a *API) paymentCollection(ctx context.Context, c Cart) (string, error) {
	had := collectionOf(c)
	started := had != ""
	if started {
		return had, nil
	}
	var made struct {
		Collection struct {
			ID string `json:"id"`
		} `json:"payment_collection"`
	}
	if err := a.Post(ctx, "/store/payment-collections", map[string]any{"cart_id": c.ID}, "", &made); err != nil {
		return "", err
	}
	return made.Collection.ID, nil
}

func (a *API) Complete(ctx context.Context, cart string) (Order, string, error) {
	var out completion
	err := a.Post(ctx, "/store/carts/"+url.PathEscape(cart)+"/complete", nil, "", &out)
	return completed(out, err)
}

func (a *API) SignIn(ctx context.Context, email, password string) error {
	var out struct {
		Token string `json:"token"`
	}
	if err := a.Post(ctx, "/auth/customer/emailpass", map[string]any{"email": email, "password": password}, "", &out); err != nil {
		return err
	}
	return a.Post(ctx, "/auth/session", nil, out.Token, nil)
}

func (a *API) Every(ctx context.Context, path, key, fields string, most int) ([]map[string]any, error) {
	return a.everyFrom(ctx, path, key, fields, most, 0, nil)
}

func (a *API) everyFrom(ctx context.Context, path, key, fields string, most, offset int, before [][]map[string]any) ([]map[string]any, error) {
	past := offset >= most
	if past {
		return slices.Concat(before...), nil
	}
	var out map[string]json.RawMessage
	if err := a.Get(ctx, path+Query("fields", fields, "limit", everyPage, "offset", strconv.Itoa(offset)), &out); err != nil {
		return nil, err
	}
	got, err := rowsOf(out, key)
	if err != nil {
		return nil, err
	}
	all := slices.Concat(before, [][]map[string]any{got})
	short := len(got) < everyPage
	if short {
		return slices.Concat(all...), nil
	}
	return a.everyFrom(ctx, path, key, fields, most, offset+everyPage, all)
}
