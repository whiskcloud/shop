package main

import (
	"context"
	"html/template"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

type Answer struct {
	Status   int
	Page     string
	Frame    Frame
	Data     any
	Location string
	JSON     any
	Cookies  []*http.Cookie
	NotFound bool
}

type Frame struct {
	Title       string
	FullTitle   string
	Description string
	Canonical   string
	Noindex     bool
	Image       string
	Head        template.HTML
	Preview     bool
	Type        string
	LD          []any
	Crumbs      []Crumb
	EverySite   bool
}

type View struct {
	Frame
	Shop       Storefront
	Name       string
	Title      string
	Canonical  string
	Image      string
	LD         []template.JS
	Alternates []Alternate
	Menus      Menus
	Cart       int
	Top        []Category
	Q          string
	Path       string
	Year       int
	CSS        template.CSS
	Page       string
	Data       any
	Notice     string
}

func redirect(to string) Answer { return Answer{Status: http.StatusSeeOther, Location: to} }

func notFound() Answer { return Answer{Status: http.StatusNotFound, NotFound: true} }

func withKey(path, fragment string, q url.Values, k, v string) string {
	all := maps.Collect(func(yield func(string, []string) bool) {
		for _, name := range slices.Sorted(maps.Keys(q)) {
			if !yield(name, q[name]) {
				return
			}
		}
		yield(k, []string{v})
	})
	return path + "?" + url.Values(all).Encode() + pick(fragment != "", "#"+fragment, "")
}

func withoutKeys(path string, q url.Values, keys []string) string {
	kept := maps.Collect(func(yield func(string, []string) bool) {
		for _, name := range slices.Sorted(maps.Keys(q)) {
			if !slices.Contains(keys, name) && !yield(name, q[name]) {
				return
			}
		}
	})
	return path + withMark(url.Values(kept).Encode())
}

type Visitor struct {
	Ctx     context.Context
	Shop    Storefront
	API     *API
	Content Content
	Ask     Asker
	URL     url.URL
	Origin  string
	Form    url.Values
	Cart    string
	Now     time.Time
}

func (v Visitor) F(k string) string { return strings.TrimSpace(v.Form.Get(k)) }

func with(p, k, v string) string {
	u, err := url.Parse(p)
	if err != nil {
		return p
	}
	return withKey(u.Path, u.Fragment, u.Query(), k, v)
}

func without(p string, keys ...string) string {
	u, err := url.Parse(p)
	if err != nil {
		return p
	}
	return withoutKeys(u.Path, u.Query(), keys)
}

func (v Visitor) Q(k string) string { return v.URL.Query().Get(k) }
