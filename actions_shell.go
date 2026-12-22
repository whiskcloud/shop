//purity:shell

package main

import (
	"net/http"
	"net/url"
	"strings"
	"time"
)

func dropCart() *http.Cookie {
	return &http.Cookie{Name: cartCookie, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: true, MaxAge: -1, Expires: time.Unix(0, 0)}
}

func orFail(err error, back func(string) string) (Answer, error) {
	why, ok := refused(err)
	if ok {
		return redirect(back(why)), nil
	}
	return Answer{}, err
}

func AddToCart(v Visitor) (Answer, error) {
	back := SafeReturn(v.F("return"), "/cart")
	failedBack := func(why string) string { return with(back, "error", why) }
	variant := v.F("variant_id")
	unchosen := variant == ""
	if unchosen {
		return redirect(failedBack("Choose an option first.")), nil
	}
	c, ok, err := v.API.Cart(v.Ctx, v.Cart)
	if err != nil {
		return Answer{}, err
	}
	id, cookies, err := v.cartFor(c, ok)
	if err != nil {
		return orFail(err, failedBack)
	}
	if err := v.API.AddLine(v.Ctx, id, variant, quantity(v.F("quantity"), 1)); err != nil {
		a, failed := orFail(err, failedBack)
		return withCookies(a, cookies), failed
	}
	return withCookies(redirect(with(without(back, "added", "error"), "added", "1")), cookies), nil
}

func (v Visitor) cartFor(c Cart, open bool) (string, []*http.Cookie, error) {
	if open {
		return c.ID, nil, nil
	}
	made, err := v.API.NewCart(v.Ctx)
	if err != nil {
		return "", nil, err
	}
	return made.ID, []*http.Cookie{keepCart(made.ID)}, nil
}

func UpdateCart(v Visitor) (Answer, error) {
	line := v.F("line_id")
	nothing := v.Cart == "" || line == ""
	if nothing {
		return redirect("/cart"), nil
	}
	if err := v.API.UpdateLine(v.Ctx, v.Cart, line, quantity(v.F("quantity"), 0)); err != nil {
		return orFail(err, cartBack)
	}
	return redirect("/cart"), nil
}

func CheckoutDetails(v Visitor) (Answer, error) {
	email := strings.ToLower(v.F("email"))
	stop, stopped := detailsStop(v.Cart, email)
	if stopped {
		return redirect(stop), nil
	}
	me, signedIn, err := v.API.Me(v.Ctx)
	if err != nil {
		return Answer{}, err
	}
	address, saved, complete := chosenAddress(me.Addresses, v.F("saved_address_id"), v.Form, v.Shop.Market.Country)
	if !complete {
		return redirect(detailsBack("Fill in your name and full address.")), nil
	}
	if err := v.API.Post(v.Ctx, "/store/carts/"+url.PathEscape(v.Cart), map[string]any{"email": email, "shipping_address": address, "billing_address": address}, "", nil); err != nil {
		return orFail(err, detailsBack)
	}
	kept, wanted := addressToKeep(signedIn, saved, v.F("save_address"), address, me.Addresses)
	if wanted {
		if err := v.API.Post(v.Ctx, "/store/customers/me/addresses", kept, "", nil); err != nil {
			return orFail(err, detailsBack)
		}
	}
	return redirect("/checkout"), nil
}

func CheckoutDelivery(v Visitor) (Answer, error) {
	cartless := v.Cart == ""
	if cartless {
		return redirect("/cart"), nil
	}
	if err := v.API.Post(v.Ctx, "/store/carts/"+url.PathEscape(v.Cart)+"/shipping-methods", map[string]any{"option_id": v.F("option_id")}, "", nil); err != nil {
		return orFail(err, deliveryBack)
	}
	return redirect("/checkout"), nil
}

func CheckoutPayment(v Visitor) (Answer, error) {
	c, ok, err := v.API.Cart(v.Ctx, v.Cart)
	if err != nil {
		return Answer{}, err
	}
	if !ok {
		return redirect("/cart"), nil
	}
	provider := v.F("provider_id")
	method, offered := find(PaymentMethods(v.Shop), func(m PaymentMethod) bool { return m.ID == provider })
	if !offered {
		return redirect(paymentBack("Choose how to pay.")), nil
	}
	session, err := v.API.StartPayment(v.Ctx, c, method.ID)
	if err != nil {
		return orFail(err, paymentBack)
	}
	switch method.Kind {
	case "bank_transfer":
		return v.complete("/checkout", http.StatusSeeOther)
	case "windcave":
		return cardPayment(session.Data), nil
	}
	return redirect("/checkout?pay=1"), nil
}

func CheckoutComplete(v Visitor) (Answer, error) {
	cartless := v.Cart == ""
	if cartless {
		return Answer{Status: http.StatusBadRequest, JSON: map[string]string{"error": "Your cart has expired."}}, nil
	}
	o, why, err := v.API.Complete(v.Ctx, v.Cart)
	if err != nil {
		return Answer{}, err
	}
	declined := why != ""
	if declined {
		return placed(o, why), nil
	}
	return withCookies(placed(o, why), []*http.Cookie{dropCart()}), nil
}

func SendCode(v Visitor) (Answer, error) {
	email, ret := strings.ToLower(v.F("email")), SafeReturn(v.F("return"), "/account")
	if err := v.API.Post(v.Ctx, "/auth/sign-in-code", map[string]any{"email": email}, "", nil); err != nil {
		return orFail(err, func(why string) string { return accountTo("return", ret, "error", why) })
	}
	return redirect(accountTo("return", ret, "step", "code", "email", email)), nil
}

func VerifyCode(v Visitor) (Answer, error) {
	email, ret := strings.ToLower(v.F("email")), SafeReturn(v.F("return"), "/account")
	code := strings.Join(strings.Fields(v.F("code")), "")
	if err := v.API.Post(v.Ctx, "/auth/sign-in-code/verify", map[string]any{"email": email, "code": code}, "", nil); err != nil {
		return orFail(err, func(why string) string { return accountTo("return", ret, "step", "code", "email", email, "error", why) })
	}
	v.API.ClaimCart(v.Ctx, v.Cart)
	return redirect(ret), nil
}

func PasswordSignIn(v Visitor) (Answer, error) {
	email, ret := strings.ToLower(v.F("email")), SafeReturn(v.F("return"), "/account")
	if err := v.API.SignIn(v.Ctx, email, v.Form.Get("password")); err != nil {
		return orFail(err, func(string) string {
			return accountTo("return", ret, "step", "password", "email", email, "error", "Wrong email or password.")
		})
	}
	v.API.ClaimCart(v.Ctx, v.Cart)
	return redirect(ret), nil
}

func Register(v Visitor) (Answer, error) {
	email, password, first, last := strings.ToLower(v.F("email")), v.Form.Get("password"), v.F("first_name"), v.F("last_name")
	ret := SafeReturn(v.F("return"), "/account")
	back := func(why string) string {
		return accountTo("return", ret, "step", "register", "email", email, "first_name", first, "last_name", last, "error", why)
	}
	problem := RegisterProblem(email, password, first, last)
	rejected := problem != ""
	if rejected {
		return redirect(back(problem)), nil
	}
	if err := v.register(email, password, first, last); err != nil {
		return orFail(err, func(why string) string { return back(alreadyTaken(why)) })
	}
	v.API.ClaimCart(v.Ctx, v.Cart)
	return redirect(ret), nil
}

func (v Visitor) register(email, password, first, last string) error {
	var token struct {
		Token string `json:"token"`
	}
	if err := v.API.Post(v.Ctx, "/auth/customer/emailpass/register", map[string]any{"email": email, "password": password}, "", &token); err != nil {
		return err
	}
	if err := v.API.Post(v.Ctx, "/store/customers", map[string]any{"email": email, "first_name": first, "last_name": last}, token.Token, nil); err != nil {
		return err
	}
	return v.API.SignIn(v.Ctx, email, password)
}

func SignOut(v Visitor) (Answer, error) {
	_ = v.API.Delete(v.Ctx, "/auth/session")
	return withCookies(redirect("/"), []*http.Cookie{dropCart()}), nil
}

func SaveDetails(v Visitor) (Answer, error) {
	profile, named := profileBody(v.F("first_name"), v.F("last_name"), v.F("phone"))
	if !named {
		return redirect(detailsBackError("Fill in your name.")), nil
	}
	err := v.API.Post(v.Ctx, "/store/customers/me", profile, "", nil)
	signedOut := unauthorised(err)
	if signedOut {
		return redirect("/account"), nil
	}
	if err != nil {
		return orFail(err, detailsBackError)
	}
	return redirect("/account#details"), nil
}

func SaveAddress(v Visitor) (Answer, error) {
	action, id := v.F("action"), url.PathEscape(v.F("id"))
	back := func(why string) string { return addressBack(action, v.F("id"), why) }
	why, err := v.changeAddress(action, id)
	rejected := why != ""
	if rejected {
		return redirect(back(why)), nil
	}
	signedOut := unauthorised(err)
	if signedOut {
		return redirect("/account"), nil
	}
	if err != nil {
		return orFail(err, back)
	}
	return redirect("/account#addresses"), nil
}

func (v Visitor) changeAddress(action, id string) (string, error) {
	change, why, known := addressChange(action, id, v.Form, v.Shop.Market.Country)
	if !known {
		return why, nil
	}
	return "", v.API.send(v.Ctx, change.method, change.path, change.body, "", nil)
}

func RequestPassword(v Visitor) (Answer, error) {
	err := v.API.Post(v.Ctx, "/auth/customer/emailpass/reset-password", map[string]any{"identifier": strings.ToLower(v.F("email"))}, "", nil)
	throttled := statusOf(err) == http.StatusTooManyRequests
	if throttled {
		return redirect("/account/password?error=" + queryEscape(err.Error())), nil
	}
	if failed := unrefused(err); failed != nil {
		return Answer{}, failed
	}
	return redirect("/account/password?sent=1"), nil
}

func SetPassword(v Visitor) (Answer, error) {
	token, email, password := v.F("token"), strings.ToLower(v.F("email")), v.Form.Get("password")
	problem := PasswordProblem(password)
	rejected := problem != ""
	if rejected {
		return redirect(passwordAgain(token, email, problem)), nil
	}
	if err := v.API.Post(v.Ctx, "/auth/customer/emailpass/update", map[string]any{"password": password}, token, nil); err != nil {
		return orFail(err, func(string) string {
			return "/account/password?error=" + queryEscape("That link has expired. Ask for a new one.")
		})
	}
	if err := v.API.SignIn(v.Ctx, email, password); err != nil {
		return orFail(err, func(why string) string { return accountTo("step", "password", "email", email, "error", why) })
	}
	v.API.ClaimCart(v.Ctx, v.Cart)
	return redirect("/account"), nil
}
