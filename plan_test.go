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
