package main

import (
	"regexp"
	"strings"
)

var portSuffix = regexp.MustCompile(`:\d+$`)

func BareHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	h = portSuffix.ReplaceAllString(h, "")
	return strings.TrimPrefix(strings.TrimSuffix(h, "."), "www.")
}

func MarketHosts(raw string) [][2]string {
	entries := filter(mapOf(strings.Split(raw, ","), strings.TrimSpace), func(s string) bool { return s != "" })
	return mapOf(entries, func(e string) [2]string {
		key, host, _ := strings.Cut(e, "=")
		return [2]string{strings.ToLower(strings.TrimSpace(key)), BareHost(host)}
	})
}

func SiteMarket(markets [][2]string, host string) string {
	if len(markets) < 2 {
		return ""
	}
	if m, ok := find(markets, func(m [2]string) bool { return m[1] == BareHost(host) }); ok {
		return m[0]
	}
	return markets[0][0]
}
