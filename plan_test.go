package main

import (
	"net/http"
	"net/url"
	"testing"
)

func TestDetailsStop(t *testing.T) {
	cases := []struct{ cart, email, want string }{
		{"", "jordan@example.com", "/cart"},
		{"", "nope", "/cart"},
		{"cart1", "nope", detailsBack("Check your email address.")},
		{"cart1", "jordan@example.com", ""},
	}
	for _, c := range cases {
		if got, stopped := detailsStop(c.cart, c.email); got != c.want || stopped != (c.want != "") {
			t.Errorf("detailsStop(%q, %q) = %q, want %q", c.cart, c.email, got, c.want)
		}
	}
}

func TestAddressToKeep(t *testing.T) {
	cases := []struct {
		signedIn, saved bool
		asked           string
		had             []Address
		wanted, first   bool
	}{
		{false, false, "1", nil, false, false},
		{true, true, "1", nil, false, false},
		{true, false, "", nil, false, false},
		{true, false, "1", nil, true, true},
		{true, false, "1", []Address{{ID: "a1"}}, true, false},
	}
	for _, c := range cases {
		body, wanted := addressToKeep(c.signedIn, c.saved, c.asked, Address{}, c.had)
		if wanted != c.wanted || (wanted && body["is_default_shipping"] != c.first) {
			t.Errorf("addressToKeep(%+v) = %v, %v", c, body, wanted)
		}
	}
}

func TestAddressChange(t *testing.T) {
	full := url.Values{"first_name": {"Jordan"}, "last_name": {"Lee"}, "address_1": {"100 Main Street"}, "city": {"Springfield"}, "postal_code": {"62701"}, "province": {"IL"}}
	const all = "/store/customers/me/addresses"
	cases := []struct {
		action            string
		form              url.Values
		method, path, why string
	}{
		{"delete", nil, http.MethodDelete, all + "/a1", ""},
		{"default", nil, http.MethodPost, all + "/a1", ""},
		{"add", full, http.MethodPost, all, ""},
		{"edit", full, http.MethodPost, all + "/a1", ""},
		{"add", url.Values{}, "", "", "Fill in your name and full address."},
		{"zap", full, "", "", "Unknown change."},
	}
	for _, c := range cases {
		got, why, ok := addressChange(c.action, "a1", c.form, "us")
		if got.method != c.method || got.path != c.path || why != c.why || ok != (c.why == "") {
			t.Errorf("addressChange(%q) = %s %s %q, want %s %s %q", c.action, got.method, got.path, why, c.method, c.path, c.why)
		}
	}
}

func TestDataReply(t *testing.T) {
	cases := []struct {
		answer Answer
		status int
		body   string
	}{
		{Answer{Status: http.StatusPaymentRequired, JSON: map[string]string{"error": "<no>"}}, 402, "{\"error\":\"\\u003cno\\u003e\"}\n"},
		{Answer{JSON: map[string]string{}}, 200, "{}\n"},
		{Answer{Status: http.StatusTeapot, Data: "<urlset/>"}, 200, "<urlset/>"},
	}
	for _, c := range cases {
		if got := dataReply(c.answer); got.status != c.status || string(got.body) != c.body {
			t.Errorf("dataReply(%+v) = %d %q, want %d %q", c.answer, got.status, got.body, c.status, c.body)
		}
	}
}

func TestReturnsFromPaying(t *testing.T) {
	cases := []struct {
		stop         func(cart, result string) (string, bool)
		cart, result string
		want         string
	}{
		{stripeStop, "", "succeeded", "/account"},
		{stripeStop, "cart1", "succeeded", ""},
		{stripeStop, "cart1", "failed", "/checkout?pay=1&error=" + queryEscape("Your payment didn't go through. Try again or pay another way.")},
		{windcaveStop, "", "approved", "/account"},
		{windcaveStop, "cart1", "approved", ""},
		{windcaveStop, "cart1", "cancelled", "/checkout?error=" + queryEscape("Payment cancelled.")},
		{windcaveStop, "cart1", "", "/checkout?error=" + queryEscape("Your card was declined. Try again or pay another way.")},
	}
	for _, c := range cases {
		if got, stopped := c.stop(c.cart, c.result); got != c.want || stopped != (c.want != "") {
			t.Errorf("cart %q, result %q: %q, want %q", c.cart, c.result, got, c.want)
		}
	}
}

func TestOwnOrder(t *testing.T) {
	me := Customer{ID: "cus1"}
	for _, c := range []struct {
		o     Order
		found bool
		own   bool
	}{{Order{CustomerID: "cus1"}, true, true}, {Order{CustomerID: "cus2"}, true, false}, {Order{CustomerID: "cus1"}, false, false}} {
		if got := ownOrder(c.o, c.found, me); got.NotFound == c.own {
			t.Errorf("%+v found %v: %+v", c.o, c.found, got)
		}
	}
}

func TestAccountSaved(t *testing.T) {
	back := func(why string) string { return "/account?error=" + why }
	for _, c := range []struct {
		err  error
		want string
	}{{nil, "/account#details"}, {&APIError{Status: 401}, "/account"}, {&APIError{Status: 400, Message: "no"}, "/account?error=no"}, {&APIError{Status: 500}, ""}} {
		got, err := accountSaved(c.err, "/account#details", back)
		if got.Location != c.want || (err != nil) != (c.want == "") {
			t.Errorf("%v: %q, %v", c.err, got.Location, err)
		}
	}
}

func TestAllRead(t *testing.T) {
	for _, c := range []struct {
		got, offset, most int
		want              bool
	}{{everyPage, 0, 50_000, false}, {everyPage - 1, 0, 50_000, true}, {everyPage, 50_000 - everyPage, 50_000, true}} {
		if allRead(c.got, c.offset, c.most) != c.want {
			t.Errorf("%+v", c)
		}
	}
}
