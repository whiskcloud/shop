package main

import (
	"net/url"
	"regexp"
	"strings"
)

type Request struct {
	Method  string
	Path    string
	Query   string
	Headers map[string]string
}

type Kind int

const (
	Health Kind = iota
	Go
	Editor
	Moved
	Static
	Admin
	Shop
)

type Action struct {
	Kind     Kind
	Location string
	Moved    Redirect
	File     StaticFile
}

type Site struct {
	Redirects []Redirect
	Public    string
	Has       func(file string) bool
	Shared    bool
}

var (
	editorPath = regexp.MustCompile(`^/cms(/|$)`)
	adminPath  = regexp.MustCompile(`^/app(/|$)`)
)

func Decide(s Site, r Request) Action {
	read := r.Method == "GET" || r.Method == "HEAD"
	switch {
	case r.Path == "/health/ready":
		return Action{Kind: Health}
	case editorPath.MatchString(r.Path):
		return Action{Kind: Editor}
	case !read:
		return Action{Kind: Shop}
	}
	if m, ok := RedirectFor(s.Redirects, r.Path, r.Query); ok {
		return Action{Kind: Moved, Moved: m}
	}
	if own := ShopAddress(r.Path); own != "" {
		return Action{Kind: Moved, Moved: Redirect{From: r.Path, To: own + withMark(r.Query), Status: 301}}
	}
	if f, ok := StaticFileFor(s.Public, r.Path); ok && s.Has(f.File) {
		return Action{Kind: Static, File: f}
	}
	if s.Shared && adminPath.MatchString(r.Path) {
		return Action{Kind: Admin}
	}
	return Action{Kind: Shop}
}

func IsStaff(h map[string]string) bool {
	roles := filter(mapOf(strings.Split(h["x-whisk-roles"], ","), strings.TrimSpace), func(s string) bool { return s != "" })
	return h["x-whisk-audience"] == "team" && h["x-whisk-user-id"] != "" && h["x-whisk-email"] != "" && some(roles, func(r string) bool { return r != "guest" })
}

func SignIn(u string) string { return "/.whisk/login?return=" + url.QueryEscape(u) }

func AdminFile(p string) string {
	rest := strings.TrimPrefix(strings.TrimPrefix(p, "/app"), "/")
	if rest == "" || rest == "index.html" || strings.ContainsAny(rest, "\\\x00") {
		return ""
	}
	if some(strings.Split(rest, "/"), func(part string) bool { return part == "" || strings.HasPrefix(part, ".") }) {
		return ""
	}
	return rest
}

func SiteHost(h map[string]string) string {
	host := pick(h["x-forwarded-host"] != "", h["x-forwarded-host"], h["host"])
	first, _, _ := strings.Cut(host, ",")
	return strings.TrimSpace(first)
}
