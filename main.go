package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html/template"
	"maps"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

type Config struct {
	Port         string
	FrontPort    string
	Root         string
	Content      string
	CMSPort      string
	DraftsAtSite bool
	Engine       string
	EngineBin    string
	App          string
	Markets      [][2]string
	Develop      bool
}

func configFrom(getenv func(string) string, args []string) Config {
	or := func(v, d string) string { return pick(v != "", v, d) }
	cmsPort := or(getenv("CMS_PORT"), "9100")
	return Config{
		Port:         or(getenv("PORT"), "9000"),
		FrontPort:    or(getenv("SHOP_FRONT_PORT"), "9102"),
		Root:         ".",
		Content:      or(contentURL(getenv), "http://127.0.0.1:"+cmsPort),
		CMSPort:      pick(contentURL(getenv) == "", cmsPort, ""),
		DraftsAtSite: getenv("WHISK_CONTENT_URL") != "",
		Engine:       strings.TrimRight(getenv("WHISK_COMMERCE_URL"), "/"),
		EngineBin:    or(getenv("WHISK_COMMERCE_ENGINE"), filepath.Join("engine", "engine")),
		App:          getenv("WHISK_APP_ID"),
		Markets:      MarketHosts(getenv("SHOP_MARKETS")),
		Develop:      some(args, func(a string) bool { return a == "develop" || a == "--develop" }),
	}
}

type front struct {
	cfg        Config
	site       Site
	theme      func() (Theme, error)
	content    Content
	editor     http.Handler
	engineHere bool
	robots     string
	client     *http.Client
	routes     *http.ServeMux
	asked      sync.Map
}

func migrating(args []string) bool { return len(args) > 1 && args[1] == "migrate" }

func engineStopped(err, cancelled error) error {
	if err != nil && cancelled == nil {
		return fmt.Errorf("the commerce engine stopped: %w", err)
	}
	return nil
}

func engineMissing(bin string) error {
	return fmt.Errorf("whisk's commerce engine is not at %s, and WHISK_COMMERCE_URL names none: run the shop with whisk dev, which downloads it, or deploy it with whisk deploy", bin)
}

func requestOf(r *http.Request) Request {
	h := maps.Collect(func(yield func(string, string) bool) {
		for _, k := range slices.Sorted(maps.Keys(r.Header)) {
			if !yield(strings.ToLower(k), strings.Join(r.Header[k], ",")) {
				return
			}
		}
		yield("host", r.Host)
	})
	return Request{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Headers: h}
}

type shopKey struct{}

func notReady(err error) []byte {
	b, _ := json.Marshal(map[string]any{"ok": false, "failed": []string{"content engine: " + err.Error()}})
	return b
}

type askedContext struct {
	s  Storefront
	at time.Time
}

const askedFor = 30 * time.Second

func stillGood(known bool, age time.Duration) bool { return known && age < askedFor }

func immutable(f StaticFile) StaticFile {
	return StaticFile{File: f.File, Ext: f.Ext, Type: f.Type, Cache: "max-age=31536000, immutable"}
}

func staticHeaders(f StaticFile, v FileVariant) map[string]string {
	all := map[string]string{"content-type": pick(v.Type != "", v.Type, f.Type), "cache-control": f.Cache, "content-encoding": v.Encoding, "vary": v.Vary}
	return maps.Collect(func(yield func(string, string) bool) {
		for _, k := range slices.Sorted(maps.Keys(all)) {
			if value := all[k]; value != "" && !yield(k, value) {
				return
			}
		}
	})
}

func origin(r *http.Request) string {
	proto := pick(r.Header.Get("x-forwarded-proto") != "", r.Header.Get("x-forwarded-proto"), "http")
	host := pick(r.Header.Get("x-forwarded-host") != "", r.Header.Get("x-forwarded-host"), r.Host)
	first, _, _ := strings.Cut(host, ",")
	return proto + "://" + strings.TrimSpace(first)
}

type handler func(v Visitor) (Answer, error)

func marketFor(markets [][2]string, host, shopKey string) string {
	if shopKey != "" && len(markets) > 1 {
		return shopKey
	}
	return SiteMarket(markets, host)
}

func answerKind(a Answer) string {
	_, isText := a.Data.(string)
	switch {
	case a.Location != "":
		return "redirect"
	case a.JSON != nil:
		return "json"
	case isText && a.Page == "" && !a.NotFound:
		return "xml"
	}
	return "page"
}

func answerStatus(a Answer) int { return cmp.Or(a.Status, http.StatusOK) }

type reply struct {
	status       int
	contentType  string
	cacheControl string
	body         []byte
}

func dataReply(a Answer) reply {
	if a.JSON == nil {
		return reply{http.StatusOK, "application/xml; charset=utf-8", "public, max-age=3600", []byte(str(a.Data))}
	}
	return reply{answerStatus(a), "application/json", "no-store", jsonLine(a.JSON)}
}

func jsonLine(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return slices.Concat(b, []byte("\n"))
}

func usableContext(status int, parsed bool) bool { return status == http.StatusOK && parsed }

func shownAnswer(a Answer) Answer {
	if a.NotFound {
		return Answer{Status: http.StatusNotFound, Page: "not-found", Frame: Frame{Title: "Not found", Noindex: true}}
	}
	return a
}

const oneMomentPage = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta http-equiv="refresh" content="15"><title>One moment</title><style>body{font:16px/1.5 system-ui,sans-serif;margin:0;display:grid;place-items:center;min-height:100vh;padding:16px;text-align:center}</style></head><body><main><h1>One moment</h1><p>The shop is busy. This page tries again by itself.</p><p><a href="/products">Back to the shop</a></p></main></body></html>`

type ViewParts struct {
	Cart       Cart
	Categories []Category
	Menus      Menus
	Home       ContentPage
	HasHome    bool
	CSS        template.CSS
	Query      url.Values
	Image      string
}

func shareSource(fr Frame, home ContentPage, hasHome bool) string {
	if fr.Image == "" && hasHome {
		return pick(AsMedia(home.Image).URL != "", AsMedia(home.Image).URL, FirstPicture(home.Layout))
	}
	return fr.Image
}

func BuildView(v Visitor, a Answer, p ViewParts) View {
	fr := a.Frame
	return View{
		Frame: fr, Shop: v.Shop, Name: v.Shop.Name,
		Title:      pick(fr.FullTitle != "", fr.FullTitle, TitleWithName(fr.Title, v.Shop.Name)),
		Canonical:  pick(fr.Canonical != "", fr.Canonical, canonicalAt(v.Origin, v.URL.Path, p.Query.Get("page"))),
		Image:      p.Image,
		LD:         mapOf(linkedData(v, fr), jsonLD),
		Alternates: pick(fr.EverySite && !fr.Noindex, v.Shop.Alternates, nil),
		Menus:      p.Menus, Cart: Count(p.Cart), Top: TopCategories(p.Categories),
		Q: p.Query.Get("q"), Path: v.URL.Path, Year: v.Now.Year(), CSS: p.CSS, Page: a.Page, Data: a.Data,
	}
}

func linkedData(v Visitor, fr Frame) []any {
	return slices.Concat(siteData(v), trailData(v, fr.Crumbs), fr.LD)
}

func siteData(v Visitor) []any {
	if v.URL.Path != "/" {
		return nil
	}
	return mapOf(SiteLD(v.Origin, v.Shop.Name), func(m map[string]any) any { return m })
}

func trailData(v Visitor, crumbs []Crumb) []any {
	if len(crumbs) == 0 {
		return nil
	}
	return []any{BreadcrumbLD(v.Origin, slices.Concat([]Crumb{{v.Shop.Name, "/"}}, crumbs))}
}

func jsonLD(d any) template.JS {
	b, _ := json.Marshal(d)
	return template.JS(strings.ReplaceAll(string(b), "<", `<`)) //nolint:gosec
}

func previewing(staff bool, asked string) bool { return staff && asked == "1" }

func pageCache(noindex, preview, staff bool) string {
	if noindex || preview || staff {
		return "private, no-store"
	}
	return "public, max-age=300"
}
