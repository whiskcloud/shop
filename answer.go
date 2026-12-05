package main

import (
	"context"
	"html/template"
	"net/http"
	"net/url"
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

func with(p, k, v string) string {
	u, err := url.Parse(p)
	if err != nil {
		return p
	}
	q := u.Query()
	q.Set(k, v)
	return u.Path + "?" + q.Encode() + pick(u.Fragment != "", "#"+u.Fragment, "")
}

func without(p string, keys ...string) string {
	u, err := url.Parse(p)
	if err != nil {
		return p
	}
	q := u.Query()
	for _, k := range keys {
		q.Del(k)
	}
	return u.Path + withMark(q.Encode())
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

func (v Visitor) Q(k string) string { return v.URL.Query().Get(k) }

func (v Visitor) F(k string) string { return strings.TrimSpace(v.Form.Get(k)) }
