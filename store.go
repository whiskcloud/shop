package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
)

type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return e.Message }

func refused(err error) (string, bool) {
	var e *APIError
	if errors.As(err, &e) && e.Status < 500 {
		return e.Message, true
	}
	return "", false
}

func statusOf(err error) int {
	var e *APIError
	if errors.As(err, &e) {
		return e.Status
	}
	return 0
}

type Visit struct {
	Cookie       string
	Proto        string
	Host         string
	ForwardedFor string
}

type API struct {
	shop   Storefront
	visit  Visit
	client *http.Client
	mu     sync.Mutex
	set    []string
}

func NewAPI(shop Storefront, visit Visit, client *http.Client) *API {
	return &API{shop: shop, visit: visit, client: client}
}

func headersFor(shop Storefront, visit Visit, cookie, bearer string, hasBody bool) map[string]string {
	all := map[string]string{
		"accept": "application/json", "x-publishable-api-key": shop.PublishableKey, "x-forwarded-proto": visit.Proto, "x-forwarded-host": visit.Host,
		"x-forwarded-for": visit.ForwardedFor, "cookie": cookie, "authorization": "Bearer " + bearer, shopAppHeader: shop.App, "content-type": "application/json",
	}
	optional := map[string]bool{"x-forwarded-for": visit.ForwardedFor != "", "cookie": cookie != "", "authorization": bearer != "", shopAppHeader: shop.App != "", "content-type": hasBody}
	return maps.Collect(func(yield func(string, string) bool) {
		for _, k := range slices.Sorted(maps.Keys(all)) {
			if keep, asked := optional[k]; (!asked || keep) && !yield(k, all[k]) {
				return
			}
		}
	})
}

func orEmpty(body any) any {
	if body == nil {
		return map[string]any{}
	}
	return body
}

func payloadOf(body any) (io.Reader, error) {
	if body == nil {
		return nil, nil
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(b), nil
}

func decodes(into any, raw []byte) bool { return into != nil && len(raw) != 0 }

func refusalOf(status int, raw []byte) error {
	if status >= 300 {
		return &APIError{Status: status, Message: ErrorMessage(raw, status)}
	}
	return nil
}

func ErrorMessage(raw []byte, status int) string {
	var body struct {
		Message string `json:"message"`
		Error   struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &body) == nil {
		if m := pick(body.Error.Message != "", body.Error.Message, body.Message); m != "" {
			return m
		}
	}
	if text := strings.TrimSpace(string(raw)); text != "" && !strings.HasPrefix(text, "{") && len(text) < 300 {
		return text
	}
	return fmt.Sprintf("The shop answered %d.", status)
}

var expiredCookie = regexp.MustCompile(`(?i);\s*(max-age=0|expires=thu, 01 jan 1970)`)

type crumb struct{ name, value string }

func put(jar []crumb, name, value string) []crumb {
	i := slices.IndexFunc(jar, func(p crumb) bool { return p.name == name })
	switch {
	case i < 0 && value == "":
		return jar
	case i < 0:
		return slices.Concat(jar, []crumb{{name, value}})
	case value == "":
		return slices.Concat(jar[:i], jar[i+1:])
	}
	return slices.Concat(jar[:i], []crumb{{name, value}}, jar[i+1:])
}

func MergedCookies(header string, set []string) string {
	visited := fold(strings.Split(header, ";"), []crumb{}, func(jar []crumb, part string) []crumb {
		if name, value, ok := strings.Cut(strings.TrimSpace(part), "="); ok && name != "" {
			return put(jar, name, value)
		}
		return jar
	})
	jar := fold(set, visited, func(jar []crumb, sc string) []crumb {
		first, _, _ := strings.Cut(sc, ";")
		if name, value, ok := strings.Cut(first, "="); ok && name != "" {
			return put(jar, name, pick(expiredCookie.MatchString(sc), "", value))
		}
		return jar
	})
	return strings.Join(mapOf(jar, func(p crumb) string { return p.name + "=" + p.value }), "; ")
}

type param struct {
	key   string
	value any
}

func Query(params ...any) string {
	pairs := slices.AppendSeq(make([]param, 0, len(params)/2), func(yield func(param) bool) {
		for i := range len(params) / 2 {
			if !yield(param{str(params[2*i]), params[2*i+1]}) {
				return
			}
		}
	})
	keys := uniq(mapOf(pairs, func(p param) string { return p.key }))
	parts := slices.Concat(mapOf(keys, func(k string) []string {
		return mapOf(valuesOf(pairs, k), func(v string) string { return url.QueryEscape(k) + "=" + url.QueryEscape(v) })
	})...)
	return withMark(strings.Join(parts, "&"))
}

func valuesOf(pairs []param, key string) []string {
	return fold(filter(pairs, func(p param) bool { return p.key == key }), []string(nil), func(had []string, p param) []string {
		switch v := p.value.(type) {
		case []string:
			return slices.Concat(had, v)
		case nil:
			return had
		}
		if s := str(p.value); s != "" {
			return []string{s}
		}
		return had
	})
}
