//purity:shell

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"time"
)

func (a *API) SetCookies() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.set)
}

func (a *API) keepCookies(set []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.set = slices.Concat(a.set, set)
}

func (a *API) send(ctx context.Context, method, path string, body any, bearer string, into any) error {
	within, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	payload, err := payloadOf(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(within, method, a.shop.API+path, payload)
	if err != nil {
		return err
	}
	for k, v := range headersFor(a.shop, a.visit, MergedCookies(a.visit.Cookie, a.SetCookies()), bearer, body != nil) {
		req.Header.Set(k, v)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	a.keepCookies(res.Header.Values("set-cookie"))
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	if err := refusalOf(res.StatusCode, raw); err != nil {
		return err
	}
	wanted := decodes(into, raw)
	if !wanted {
		return nil
	}
	return json.Unmarshal(raw, into)
}

func (a *API) Get(ctx context.Context, path string, into any) error {
	return a.send(ctx, http.MethodGet, path, nil, "", into)
}

func (a *API) Post(ctx context.Context, path string, body any, bearer string, into any) error {
	return a.send(ctx, http.MethodPost, path, orEmpty(body), bearer, into)
}

func (a *API) Delete(ctx context.Context, path string) error {
	return a.send(ctx, http.MethodDelete, path, nil, "", nil)
}
