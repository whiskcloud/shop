package main

import (
	"encoding/json"
	"net/http"
)

const (
	cartCookie    = "shop_cart"
	productFields = "+metadata,*variants.calculated_price,+variants.inventory_quantity,*variants.options,*options,*options.values,*images,*categories"
	cardFields    = "id,handle,title,thumbnail,*variants.calculated_price"
	cartFields    = "*items,*items.variant,*items.variant.product,*shipping_methods,*shipping_address,*billing_address,*payment_collection,*payment_collection.payment_sessions,*promotions,+item_subtotal,+shipping_subtotal,+items.subtotal"
	orderFields   = "id,display_id,email,customer_id,created_at,status,payment_status,fulfillment_status,currency_code,*items,*shipping_address,*shipping_methods,+item_total,+item_subtotal,+shipping_total,+shipping_subtotal,+items.subtotal,+tax_total,+discount_total,+total,*payment_collections.payments,*payment_collections.payment_sessions"
)

type ProductQuery struct {
	Q, Category, Collection string
	Limit, Offset           int
}

const everyPage = 200

func cartRead(c Cart, err error) (Cart, bool, error) {
	switch s := statusOf(err); {
	case s == http.StatusNotFound || s == http.StatusBadRequest:
		return Cart{}, false, nil
	case err != nil:
		return Cart{}, false, err
	}
	return c, c.CompletedAt == nil, nil
}

func unauthorised(err error) bool {
	s := statusOf(err)
	return s == http.StatusUnauthorized || s == http.StatusForbidden
}

func customerRead(c Customer, err error) (Customer, bool, error) {
	switch {
	case unauthorised(err):
		return Customer{}, false, nil
	case err != nil:
		return Customer{}, false, err
	}
	return c, true, nil
}

func orderRead(o Order, err error) (Order, bool, error) {
	switch {
	case statusOf(err) == http.StatusNotFound:
		return Order{}, false, nil
	case err != nil:
		return Order{}, false, err
	}
	return o, true, nil
}

func collectionOf(c Cart) string {
	if c.PaymentCollection == nil {
		return ""
	}
	return c.PaymentCollection.ID
}

type completion struct {
	Type  string `json:"type"`
	Order *Order `json:"order"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func completed(out completion, err error) (Order, string, error) {
	if why, ok := refused(err); ok {
		return Order{}, why, nil
	}
	switch {
	case err != nil:
		return Order{}, "", err
	case out.Type == "order" && out.Order != nil:
		return *out.Order, "", nil
	case out.Error != nil && out.Error.Message != "":
		return Order{}, out.Error.Message, nil
	}
	return Order{}, "The payment didn't go through.", nil
}

func rowsOf(out map[string]json.RawMessage, key string) ([]map[string]any, error) {
	raw, ok := out[key]
	if !ok {
		return nil, nil
	}
	var got []map[string]any
	failed := json.Unmarshal(raw, &got)
	return got, failed
}

func allRead(got, offset, most int) bool { return got < everyPage || offset+everyPage >= most }
