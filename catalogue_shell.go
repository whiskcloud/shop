//purity:shell

package main

import (
	"fmt"
	"net/url"
	"time"
)

func DateIn(s, zone string) string {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return ""
	}
	return inZone(t, zone).Format("2 Jan 2006")
}

func inZone(t time.Time, zone string) time.Time {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return t
	}
	return t.In(loc)
}

func PagerFor(base url.URL, count, page, perPage int) Pager {
	return pagerFor(base.Path, base.Query(), count, page, perPage)
}

func PageNumber(q url.Values) int {
	var n int
	_, err := fmt.Sscan(q.Get("page"), &n)
	return pageFrom(n, err)
}
