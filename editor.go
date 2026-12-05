package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const contentKeyHeader = "X-Whisk-Content-Key"

func contentURL(getenv func(string) string) string {
	return strings.TrimRight(pick(getenv("WHISK_CONTENT_URL") != "", getenv("WHISK_CONTENT_URL"), getenv("CMS_URL")), "/")
}

type Engine struct {
	Bin    string
	Listen string
	Key    string
}

func engineFor(getenv func(string) string, root, port, key string) Engine {
	// doctor: allow W020
	return Engine{Bin: pick(getenv("WHISK_CONTENT_ENGINE") != "", getenv("WHISK_CONTENT_ENGINE"), filepath.Join(root, "engine", "content")), Listen: "127.0.0.1:" + port, Key: key}
}

func EngineEnv(e Engine) []string {
	return []string{"WHISK_CONTENT_KEY=" + e.Key, "WHISK_CONTENT_LISTEN=" + e.Listen}
}

func newKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func RestartDelay(failures int) time.Duration {
	if failures < 1 {
		failures = 1
	}
	if failures > 7 {
		return time.Minute
	}
	return min(time.Minute, time.Second<<(failures-1))
}

func runEngine(ctx context.Context, e Engine, dir string) error {
	if st, err := os.Stat(e.Bin); err != nil || !st.Mode().IsRegular() {
		return fmt.Errorf("whisk's content engine is not at %s, and WHISK_CONTENT_URL names none: run the site with whisk dev, which downloads it, or deploy it with whisk deploy", e.Bin)
	}
	command := func() *exec.Cmd {
		cmd := exec.Command(e.Bin, "serve") //nolint:noctx,gosec
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), EngineEnv(e)...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd
	}
	go func() {
		failures := 0
		for ctx.Err() == nil {
			cmd := command()
			started := time.Now()
			if err := cmd.Start(); err == nil {
				done := make(chan struct{})
				go func() {
					if err := cmd.Wait(); err != nil {
						slog.Warn("content engine: exited", "error", err.Error())
					}
					close(done)
				}()
				select {
				case <-ctx.Done():
					_ = cmd.Process.Signal(os.Interrupt)
					<-done
					return
				case <-done:
				}
			}
			failures = pick(time.Since(started) > 2*time.Minute, 1, failures+1)
			slog.Warn("content engine: stopped; starting again", "inSeconds", RestartDelay(failures).Seconds())
			select {
			case <-ctx.Done():
				return
			case <-time.After(RestartDelay(failures)):
			}
		}
	}()
	return nil
}

func editorProxy(base, key string) http.Handler {
	target, _ := url.Parse(base)
	p := &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) {
		pr.SetURL(target)
		pr.Out.Host = pr.In.Host
		for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto"} {
			if v := pr.In.Header.Values(h); len(v) > 0 {
				pr.Out.Header[h] = v
			}
		}
		pr.Out.Header.Del(contentKeyHeader)
		if key != "" {
			pr.Out.Header.Set(contentKeyHeader, key)
		}
	}}
	p.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("retry-after", "5")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write(ErrorBody("CMS_UNAVAILABLE", "The site editor is starting.", "Try again in a few seconds."))
	}
	return p
}
