package main

import (
	"html/template"
	"maps"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// doctor: allow W097
func rawHTML(s string) template.HTML { return template.HTML(s) } //nolint:gosec

func truncate(s string, n int) string {
	r := []rune(s)
	return string(r[:min(n, len(r))])
}

func pathEscape(s string) string  { return url.PathEscape(s) }
func queryEscape(s string) string { return url.QueryEscape(s) }

func keepCart(id string) *http.Cookie {
	return &http.Cookie{Name: cartCookie, Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: true, MaxAge: 30 * 24 * 3600}
}

func quantity(s string, low int) int {
	return min(999, max(low, int(math.Floor(asked(s, low)))))
}

func asked(s string, low int) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(n) {
		return float64(low)
	}
	return n
}

func withCookies(a Answer, cookies []*http.Cookie) Answer {
	return Answer{Status: a.Status, Page: a.Page, Frame: a.Frame, Data: a.Data, Location: a.Location, JSON: a.JSON, Cookies: cookies, NotFound: a.NotFound}
}

func detailsBack(why string) string { return "/checkout?edit=details&error=" + queryEscape(why) }

func deliveryBack(why string) string { return "/checkout?edit=delivery&error=" + queryEscape(why) }

func paymentBack(why string) string { return "/checkout?error=" + queryEscape(why) }

func cartBack(why string) string { return "/cart?error=" + queryEscape(why) }

func detailsBackError(why string) string {
	return "/account?error=" + queryEscape(why) + "#details"
}

func chosenAddress(addresses []Address, id string, form url.Values, country string) (address Address, saved, complete bool) {
	found, was := find(addresses, func(a Address) bool { return id != "" && a.ID == id })
	if was {
		return found.Plain(), true, true
	}
	given, missing := AddressFrom(form, country)
	return given, false, missing == nil
}

func detailsStop(cart, email string) (string, bool) {
	switch {
	case cart == "":
		return "/cart", true
	case !emailShape.MatchString(email):
		return detailsBack("Check your email address."), true
	}
	return "", false
}

func addressToKeep(signedIn, saved bool, asked string, a Address, had []Address) (map[string]any, bool) {
	if !signedIn || saved || asked != "1" {
		return nil, false
	}
	return addressBody(a, len(had) == 0), true
}

func profileBody(first, last, phone string) (map[string]any, bool) {
	if first == "" || last == "" {
		return nil, false
	}
	return map[string]any{"first_name": first, "last_name": last, "phone": pick[any](phone != "", phone, nil)}, true
}

type apiChange struct {
	method string
	path   string
	body   any
}

func addressChange(action, id string, form url.Values, country string) (change apiChange, why string, ok bool) {
	const addresses = "/store/customers/me/addresses"
	one := addresses + "/" + id
	switch action {
	case "delete":
		return apiChange{method: http.MethodDelete, path: one}, "", true
	case "default":
		return apiChange{http.MethodPost, one, map[string]any{"is_default_shipping": true, "is_default_billing": true}}, "", true
	case "add", "edit":
		address, missing := AddressFrom(form, country)
		if missing != nil {
			return apiChange{}, "Fill in your name and full address.", false
		}
		return apiChange{http.MethodPost, pick(action == "add", addresses, one), address}, "", true
	}
	return apiChange{}, "Unknown change.", false
}

func addressBody(a Address, first bool) map[string]any {
	return map[string]any{"first_name": a.FirstName, "last_name": a.LastName, "company": a.Company, "address_1": a.Address1,
		"address_2": a.Address2, "city": a.City, "postal_code": a.PostalCode, "province": a.Province,
		"country_code": a.CountryCode, "phone": a.Phone, "is_default_shipping": first}
}

func cardPayment(data map[string]any) Answer {
	to, _ := data["redirect_url"].(string)
	if !strings.HasPrefix(to, "https://") {
		return redirect(paymentBack("Card payments are unavailable right now."))
	}
	return redirect(to)
}

func placed(o Order, why string, spent *http.Cookie) Answer {
	if why != "" {
		return Answer{Status: http.StatusPaymentRequired, JSON: map[string]string{"error": why}}
	}
	return Answer{Status: http.StatusOK, JSON: map[string]string{"location": "/order/" + pathEscape(o.ID)}, Cookies: []*http.Cookie{spent}}
}

func accountTo(pairs ...string) string {
	q := maps.Collect(func(yield func(string, []string) bool) {
		for i := range len(pairs) / 2 {
			name, value := pairs[2*i], pairs[2*i+1]
			if (value != "" || name == "error") && !yield(name, []string{value}) {
				return
			}
		}
	})
	return "/account?" + url.Values(q).Encode()
}

func alreadyTaken(why string) string {
	if strings.Contains(strings.ToLower(why), "exist") {
		return "That email already has an account. Sign in with a code, or reset the password."
	}
	return why
}

func addressBack(action, id, why string) string {
	return "/account?" + addressQuery(action, id, why).Encode() + "#addresses"
}

func addressQuery(action, id, why string) url.Values {
	switch action {
	case "add":
		return url.Values{"error": {why}, "address": {"new"}}
	case "edit":
		return url.Values{"error": {why}, "address": {id}}
	}
	return url.Values{"error": {why}}
}

func unrefused(err error) error {
	if _, ok := refused(err); ok {
		return nil
	}
	return err
}

func passwordAgain(token, email, problem string) string {
	return "/account/password?" + url.Values{"token": {token}, "email": {email}, "error": {problem}}.Encode()
}

func orFail(err error, back func(string) string) (Answer, error) {
	why, ok := refused(err)
	if ok {
		return redirect(back(why)), nil
	}
	return Answer{}, err
}

func accountSaved(err error, to string, back func(string) string) (Answer, error) {
	switch {
	case unauthorised(err):
		return redirect("/account"), nil
	case err != nil:
		return orFail(err, back)
	}
	return redirect(to), nil
}

func lineNamed(cart, line string) bool { return cart != "" && line != "" }

func stripeStop(cart, status string) (string, bool) {
	switch {
	case cart == "":
		return "/account", true
	case status == "failed":
		return "/checkout?pay=1&error=" + queryEscape("Your payment didn't go through. Try again or pay another way."), true
	}
	return "", false
}

func windcaveStop(cart, result string) (string, bool) {
	switch {
	case cart == "":
		return "/account", true
	case result == "approved":
		return "", false
	case result == "cancelled":
		return "/checkout?error=" + queryEscape("Payment cancelled."), true
	}
	return "/checkout?error=" + queryEscape("Your card was declined. Try again or pay another way."), true
}

func ownOrder(o Order, found bool, me Customer) Answer {
	if !found || o.CustomerID != me.ID {
		return notFound()
	}
	return orderAnswer("my-order", o)
}

func methodOffered(shop Storefront, id string) (PaymentMethod, bool) {
	return find(PaymentMethods(shop), func(m PaymentMethod) bool { return m.ID == id })
}
