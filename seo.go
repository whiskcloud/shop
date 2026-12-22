package main

import (
	"fmt"
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func canonicalAt(origin, path, page string) string {
	n, err := strconv.Atoi(page)
	return origin + path + pick(err == nil && n > 1, fmt.Sprintf("?page=%d", n), "")
}

func shareTarget(u string) string {
	if at := strings.Index(u, "/.whisk/img/"); at >= 0 {
		base, _, _ := strings.Cut(u[at:], "?")
		return base + "?w=1200&format=jpeg"
	}
	return u
}

func FirstPicture(v any) string { return firstPicture(v, 0) }

func firstPicture(v any, depth int) string {
	if depth > 6 {
		return ""
	}
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			if f := firstPicture(e, depth+1); f != "" {
				return f
			}
		}
	case []Block:
		for _, e := range x {
			if f := firstPicture(e, depth+1); f != "" {
				return f
			}
		}
	case map[string]any:
		if m, ok := x["image"].(map[string]any); ok {
			if u, ok := m["url"].(string); ok && !strings.HasPrefix(str(m["mimeType"]), "video/") {
				return u
			}
		}
		for _, k := range slices.Sorted(maps.Keys(x)) {
			switch x[k].(type) {
			case []any, map[string]any:
				if f := firstPicture(x[k], depth+1); f != "" {
					return f
				}
			}
		}
	}
	return ""
}

func WithTax(amount float64, m Market) float64 {
	if m.TaxInclusive {
		return amount
	}
	return math.Round(amount*(100+m.TaxRate)) / 100
}

const ld = "https://schema.org"

func SiteLD(origin, name string) []map[string]any {
	return []map[string]any{
		{"@context": ld, "@type": "Organization", "@id": origin + "/#organization", "name": name, "url": origin + "/"},
		{"@context": ld, "@type": "WebSite", "@id": origin + "/#website", "name": name, "url": origin + "/", "publisher": map[string]any{"@id": origin + "/#organization"}},
	}
}

type Crumb struct {
	Name string
	Path string
}

func BreadcrumbLD(origin string, crumbs []Crumb) map[string]any {
	items := slices.AppendSeq(make([]map[string]any, 0, len(crumbs)), func(yield func(map[string]any) bool) {
		for i, c := range crumbs {
			if !yield(map[string]any{"@type": "ListItem", "position": i + 1, "name": c.Name, "item": origin + c.Path}) {
				return
			}
		}
	})
	return map[string]any{"@context": ld, "@type": "BreadcrumbList", "itemListElement": items}
}

func productSources(p Product) []string {
	sources := mapOf(p.Images, func(i struct {
		URL string `json:"url"`
	}) string {
		return i.URL
	})
	if len(sources) == 0 && p.Thumbnail != "" {
		return []string{p.Thumbnail}
	}
	return sources
}

func brandOf(metadata map[string]any, shop string) string {
	if b, ok := metadata["brand"].(string); ok && strings.TrimSpace(b) != "" {
		return strings.TrimSpace(b)
	}
	return shop
}

func keysWhere(all map[string]any, present map[string]bool) map[string]any {
	return maps.Collect(func(yield func(string, any) bool) {
		for _, k := range slices.Sorted(maps.Keys(all)) {
			if keep, optional := present[k]; (!optional || keep) && !yield(k, all[k]) {
				return
			}
		}
	})
}

func offerFor(v Variant, u string, m Market) map[string]any {
	return keysWhere(map[string]any{
		"@type": "Offer", "url": u, "price": WithTax(v.Price.Calculated, m), "priceCurrency": strings.ToUpper(v.Price.CurrencyCode),
		"availability": ld + "/" + pick(InStock(v), "InStock", "OutOfStock"), "itemCondition": ld + "/NewCondition", "sku": v.SKU,
	}, map[string]bool{"sku": v.SKU != ""})
}

func productLD(p Product, origin, shop string, m Market, sku string, shared []string) map[string]any {
	u := origin + "/products/" + p.Handle
	images := filter(shared, func(s string) bool { return s != "" })
	offers := mapOf(filter(p.Variants, func(v Variant) bool { return v.Price != nil }), func(v Variant) map[string]any { return offerFor(v, u, m) })
	return keysWhere(map[string]any{
		"@context": ld, "@type": "Product", "name": p.Title, "url": u, "brand": map[string]any{"@type": "Brand", "name": brandOf(p.Metadata, shop)},
		"offers": offers, "description": p.Description, "image": images, "sku": sku,
	}, map[string]bool{"description": p.Description != "", "image": len(images) > 0, "sku": sku != ""})
}

const titleMax = 60

func TitleWithName(title, name string) string {
	switch whole := title + " | " + name; {
	case title == "":
		return name
	case len([]rune(whole)) <= titleMax:
		return whole
	}
	return title
}

const descriptionMax = 155

var sitemapLine = regexp.MustCompile(`(?i)^\s*sitemap\s*:`)

func ListDescription(what string, titles []string, name string) string {
	const more = " and more."
	lead := what + " at " + name
	all := listed(lead, titles)
	if len([]rune(all)) <= descriptionMax {
		return all
	}
	return shortened(string([]rune(all)[:descriptionMax-len(more)]), len(lead)) + more
}

func listed(lead string, titles []string) string {
	if len(titles) > 0 {
		return lead + ": " + strings.Join(titles, ", ") + "."
	}
	return lead + "."
}

func shortened(cut string, lead int) string {
	at := breakAt(cut, lead)
	if at > 0 {
		return strings.TrimRight(cut[:at], ",:")
	}
	return strings.TrimRight(cut, ",:")
}

func breakAt(cut string, lead int) int {
	comma := strings.LastIndex(cut, ",")
	if comma <= lead {
		return strings.LastIndex(cut, " ")
	}
	return comma
}

func RobotsTxt(origin, own string) string {
	shop := []string{"User-agent: *", "Allow: /.whisk/", "Allow: /cms/api/media/file/",
		"Disallow: /cart$", "Disallow: /cart/", "Disallow: /checkout$", "Disallow: /checkout/", "Disallow: /account$", "Disallow: /account/",
		"Disallow: /order/", "Disallow: /app", "Disallow: /cms", "", "Sitemap: " + origin + "/sitemap.xml", ""}
	site := strings.TrimRight(strings.Join(filter(strings.Split(own, "\n"), func(l string) bool { return !sitemapLine.MatchString(l) }), "\n"), " \t\r\n")
	if strings.TrimSpace(site) == "" {
		return strings.Join(shop, "\n")
	}
	return strings.Join(slices.Concat([]string{site, "", "# The shop"}, shop), "\n")
}

func CanonicalURL(origin string, u url.URL) string {
	return canonicalAt(origin, u.Path, u.Query().Get("page"))
}

func AbsoluteURL(origin, u string) string {
	blank := u == ""
	if blank {
		return ""
	}
	base, err := url.Parse(origin + "/")
	if err != nil {
		return ""
	}
	ref, err := url.Parse(u)
	if err != nil {
		return ""
	}
	return base.ResolveReference(ref).String()
}

func ShareImage(origin, u string) string {
	return AbsoluteURL(origin, shareTarget(u))
}

func ProductLD(p Product, origin, shop string, m Market, sku string) map[string]any {
	shared := mapOf(productSources(p), func(s string) string { return ShareImage(origin, s) })
	return productLD(p, origin, shop, m, sku, shared)
}
