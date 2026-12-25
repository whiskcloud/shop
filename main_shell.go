//purity:shell

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("the shop's front stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg := configFrom(os.Getenv, os.Args[1:])
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	migrates := migrating(os.Args)
	if migrates {
		return migrate(ctx, cfg)
	}
	return serveShop(ctx, stop, cfg)
}

func serveShop(ctx context.Context, stop context.CancelFunc, cfg Config) error {
	key, err := startEditor(ctx, cfg)
	if err != nil {
		return err
	}
	at := func(f string) string { return filepath.Join(cfg.Root, f) }
	themes, err := themeSource(cfg.Develop, at("theme"))
	if err != nil {
		return fmt.Errorf("the theme does not parse: %w", err)
	}
	shared := given(cfg.Engine)
	f := newFront(cfg, at, themes, key)
	f.routes = f.shopRoutes()

	if shared {
		return serve(ctx, "0.0.0.0:"+cfg.Port, withHealth(f, f.ready))
	}
	return f.besideEngine(ctx, stop)
}

func themeSource(develop bool, dir string) (func() (Theme, error), error) {
	load := func() (Theme, error) { return LoadTheme(os.DirFS(dir), "shop.css", ShopFuncs()) }
	theme, err := load()
	if err != nil {
		return nil, err
	}
	return pick(develop, load, func() (Theme, error) { return theme, nil }), nil
}

func newFront(cfg Config, at func(string) string, themes func() (Theme, error), key string) *front {
	return &front{
		cfg:        cfg,
		site:       Site{Redirects: ParseRedirects(fileOrNothing(at("redirects.json"))), Public: at("public"), Has: isFile, Shared: given(cfg.Engine)},
		theme:      themes,
		content:    NewHTTPContent(cfg.Content, cfg.DraftsAtSite, key),
		editor:     editorProxy(cfg.Content, key),
		engineHere: given(key),
		robots:     string(fileOrNothing(at("robots.txt"))),
		client:     &http.Client{Timeout: 20 * time.Second},
	}
}

func fileOrNothing(f string) []byte {
	b, _ := os.ReadFile(f)
	return b
}

func (f *front) besideEngine(ctx context.Context, stop context.CancelFunc) error {
	present := isFile(f.cfg.EngineBin)
	if !present {
		return engineMissing(f.cfg.EngineBin)
	}
	done := make(chan error, 1)
	go func() { done <- serve(ctx, "127.0.0.1:"+f.cfg.FrontPort, withHealth(f, f.ready)) }()
	cmd := exec.CommandContext(ctx, f.cfg.EngineBin, "serve")
	cmd.Env = slices.Concat(os.Environ(), []string{"PORT=" + f.cfg.Port, "SHOP_FRONT_URL=http://127.0.0.1:" + f.cfg.FrontPort})
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()
	if failed := engineStopped(err, ctx.Err()); failed != nil {
		return failed
	}
	stop()
	return <-done
}

func startEditor(ctx context.Context, cfg Config) (string, error) {
	elsewhere := cfg.CMSPort == ""
	if elsewhere {
		return "", nil
	}
	key, err := newKey()
	if err != nil {
		return "", err
	}
	if err := runEngine(ctx, engineFor(os.Getenv, cfg.Root, cfg.CMSPort, key), cfg.Root); err != nil {
		return "", err
	}
	return key, nil
}

func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 150 * time.Second}
}

func serve(ctx context.Context, addr string, h http.Handler) error {
	srv := newServer(addr, h)
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	slog.Info("listening", "address", addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func isFile(f string) bool {
	st, err := os.Stat(f)
	return err == nil && st.Mode().IsRegular()
}

func writeError(w http.ResponseWriter, status int, code, message, fix string) {
	w.Header().Set("content-type", "application/json")
	w.Header().Set("cache-control", "no-store")
	busy := status == http.StatusServiceUnavailable
	if busy {
		w.Header().Set("retry-after", "5")
	}
	w.WriteHeader(status)
	_, _ = w.Write(ErrorBody(code, message, fix))
}

func (f *front) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	sent := r.Header.Get(storefrontHeader)
	r.Header.Del(storefrontHeader)
	req := requestOf(r)
	a := Decide(f.site, req)
	switch a.Kind {
	case Health:
		f.ready(w, r)
	case Go:
		w.Header().Set("cache-control", "no-store")
		http.Redirect(w, r, a.Location, http.StatusFound)
	case Editor:
		f.editor.ServeHTTP(w, r)
	case Moved:
		moved(w, r, a.Moved)
	case Static:
		sendFile(w, r, a.File)
	case Admin:
		f.admin(w, r)
	case Shop:
		f.shopPage(w, r, req, sent)
	}
}

func (f *front) shopPage(w http.ResponseWriter, r *http.Request, req Request, sent string) {
	shop, ok := f.storefront(r.Context(), req, sent)
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "SHOP_FRONT_UNAVAILABLE", "The shop's pages cannot be shown right now.", "Try again in a few seconds.")
		return
	}
	f.routes.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), shopKey{}, shop)))
}

func moved(w http.ResponseWriter, r *http.Request, m Redirect) {
	w.Header().Set("cache-control", "public, max-age=300")
	switch m.Status {
	case http.StatusGone:
		w.Header().Set("content-type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusGone)
		_, _ = io.WriteString(w, "This page has been removed.")
	default:
		http.Redirect(w, r, m.To, m.Status)
	}
}

func (f *front) ready(w http.ResponseWriter, r *http.Request) {
	if err := f.askEngine(r.Context()); err != nil {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("cache-control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write(notReady(err))
		return
	}
	w.Header().Set("content-type", "application/json")
	w.Header().Set("cache-control", "no-store")
	_, _ = io.WriteString(w, `{"ok":true}`)
}

func (f *front) askEngine(ctx context.Context) error {
	if !f.engineHere {
		return nil
	}
	within, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := f.content.Listed(within, Asker{})
	return err
}

func (f *front) lastAsked(host string) (askedContext, bool) {
	v, _ := f.asked.Load(host)
	last, known := v.(askedContext)
	return last, known
}

func (f *front) storefront(ctx context.Context, req Request, sent string) (Storefront, bool) {
	own := f.cfg.Engine == ""
	if own {
		return StorefrontFrom(sent)
	}
	return f.engineStorefront(ctx, SiteHost(req.Headers))
}

func (f *front) engineStorefront(ctx context.Context, host string) (Storefront, bool) {
	last, known := f.lastAsked(host)
	current := stillGood(known, time.Since(last.at))
	if current {
		return last.s, true
	}
	return f.askStorefront(ctx, host, last, known)
}

func (f *front) askStorefront(ctx context.Context, host string, last askedContext, known bool) (Storefront, bool) {
	within, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ask, err := http.NewRequestWithContext(within, http.MethodGet, f.cfg.Engine+"/whisk-engine/storefront?host="+url.QueryEscape(host), nil)
	if err != nil {
		return Storefront{}, false
	}
	ask.Header.Set("accept", "application/json")
	ask.Header.Set(shopAppHeader, f.cfg.App)
	res, err := f.client.Do(ask)
	if err != nil {
		slog.Error("front: the commerce engine did not answer", "error", err.Error())
		return last.s, known
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	s, ok := EngineContext(body, f.cfg.Engine, f.cfg.App)
	good := usableContext(res.StatusCode, ok)
	if !good {
		slog.Error("front: the commerce engine gave no storefront context", "status", res.StatusCode)
		return Storefront{}, false
	}
	f.asked.Store(host, askedContext{s, time.Now()})
	return s, true
}

func (f *front) admin(w http.ResponseWriter, r *http.Request) {
	root := filepath.Join(f.cfg.Root, "public", "admin")
	w.Header().Set("vary", "Origin, Cache-Control")
	file, there := heldFile(root, "/"+AdminFile(r.URL.Path))
	if there {
		sendFile(w, r, immutable(file))
		return
	}
	page, err := os.ReadFile(filepath.Join(root, "index.html"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("content-type", "text/html; charset=utf-8")
	w.Header().Set("cache-control", "no-cache")
	send(w, r, page)
}

func heldFile(root, path string) (StaticFile, bool) {
	file, named := StaticFileFor(root, path)
	return file, named && isFile(file.File)
}

func send(w http.ResponseWriter, r *http.Request, body []byte) {
	switch r.Method {
	case http.MethodHead:
	default:
		_, _ = w.Write(body)
	}
}

func sendFile(w http.ResponseWriter, r *http.Request, f StaticFile) {
	v := FileVariantFor(f, r.Header.Get("accept"), r.Header.Get("accept-encoding"), isFile)
	file, err := os.Open(v.File)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	h := w.Header()
	for k, value := range staticHeaders(f, v) {
		h.Set(k, value)
	}
	if st, err := file.Stat(); err == nil {
		h.Set("content-length", fmt.Sprint(st.Size()))
	}
	switch r.Method {
	case http.MethodHead:
	default:
		_, _ = io.Copy(w, file)
	}
}

func (f *front) shopRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	f.catalogueRoutes(mux)
	f.checkoutRoutes(mux)
	f.accountRoutes(mux)
	f.siteRoutes(mux)
	return mux
}

func (f *front) catalogueRoutes(mux *http.ServeMux) {
	f.page(mux, "GET /{$}", ContentPageAt)
	f.page(mux, "GET /products", func(v Visitor) (Answer, error) { return ShopHome(v, "Products") })
	f.pageFor(mux, "GET /products/{handle}", "handle", ProductPageAt)
	f.pageFor(mux, "GET /categories/{path...}", "path", CategoryPage)
	f.pageFor(mux, "GET /collections/{handle}", "handle", CollectionPage)
	f.page(mux, "GET /search", SearchPage)
}

func (f *front) checkoutRoutes(mux *http.ServeMux) {
	f.page(mux, "GET /cart", CartPage)
	f.page(mux, "POST /cart/add", AddToCart)
	f.page(mux, "POST /cart/update", UpdateCart)
	f.page(mux, "GET /checkout", CheckoutPage)
	f.page(mux, "POST /checkout/details", CheckoutDetails)
	f.page(mux, "POST /checkout/delivery", CheckoutDelivery)
	f.page(mux, "POST /checkout/payment", CheckoutPayment)
	f.page(mux, "POST /checkout/complete", CheckoutComplete)
	f.page(mux, "GET /checkout/return/stripe", StripeReturn)
	f.page(mux, "GET /checkout/return/windcave", WindcaveReturn)
}

func (f *front) accountRoutes(mux *http.ServeMux) {
	f.page(mux, "GET /account", AccountPage)
	f.page(mux, "GET /account/password", PasswordPage)
	f.pageFor(mux, "GET /account/orders/{id}", "id", MyOrderPage)
	f.page(mux, "POST /account/code", SendCode)
	f.page(mux, "POST /account/code/verify", VerifyCode)
	f.page(mux, "POST /account/sign-in", PasswordSignIn)
	f.page(mux, "POST /account/register", Register)
	f.page(mux, "POST /account/sign-out", SignOut)
	f.page(mux, "POST /account/details", SaveDetails)
	f.page(mux, "POST /account/addresses", SaveAddress)
	f.page(mux, "POST /account/password/request", RequestPassword)
	f.page(mux, "POST /account/password/set", SetPassword)
}

func (f *front) siteRoutes(mux *http.ServeMux) {
	f.pageFor(mux, "GET /order/{id}", "id", OrderPage)
	f.page(mux, "GET /sitemap.xml", SitemapPage)
	mux.HandleFunc("GET /robots.txt", f.robotsTxt)
	f.page(mux, "GET /", ContentPageAt)
	mux.HandleFunc("/", methodNotAllowed)
}

func (f *front) page(mux *http.ServeMux, pattern string, h handler) {
	mux.Handle(pattern, f.serveShop(h))
}

func (f *front) pageFor(mux *http.ServeMux, pattern, name string, h func(Visitor, string) (Answer, error)) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		f.serveShop(func(v Visitor) (Answer, error) { return h(v, r.PathValue(name)) }).ServeHTTP(w, r)
	})
}

func (f *front) robotsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "text/plain; charset=utf-8")
	w.Header().Set("cache-control", "public, max-age=3600")
	_, _ = io.WriteString(w, RobotsTxt(origin(r), f.robots))
}

func methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "This address takes no "+r.Method+".", "Use GET for pages and the shop's forms for changes.")
}

func (f *front) serveShop(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		shop, _ := r.Context().Value(shopKey{}).(Storefront)
		if err := readForm(w, r); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "The form could not be read.", "Send the form again, under 64 KB.")
			return
		}
		v := f.visitor(r, shop)
		answer, err := h(v)
		if err != nil {
			f.oneMoment(w, err)
			return
		}
		f.write(w, r, v, answer)
	})
}

func readForm(w http.ResponseWriter, r *http.Request) error {
	switch r.Method {
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		return r.ParseForm()
	}
	return nil
}

func cartOf(r *http.Request) string {
	c, err := r.Cookie(cartCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func (f *front) visitor(r *http.Request, shop Storefront) Visitor {
	req := requestOf(r)
	market := marketFor(f.cfg.Markets, SiteHost(req.Headers), shop.Market.Key)
	preview := previewing(IsStaff(req.Headers), r.URL.Query().Get("preview"))
	o := origin(r)
	proto, host, _ := strings.Cut(o, "://")
	return Visitor{
		Ctx: r.Context(), Shop: shop, Content: f.content, URL: *r.URL, Origin: o, Form: r.PostForm, Cart: cartOf(r), Now: time.Now(),
		Ask: Asker{Preview: preview, Identity: req.Headers, Market: market},
		API: NewAPI(shop, Visit{Cookie: r.Header.Get("cookie"), Proto: proto, Host: host, ForwardedFor: r.Header.Get("x-forwarded-for")}, f.client),
	}
}

func (f *front) write(w http.ResponseWriter, r *http.Request, v Visitor, a Answer) {
	for _, c := range v.API.SetCookies() {
		w.Header().Add("set-cookie", c)
	}
	for _, c := range a.Cookies {
		http.SetCookie(w, c)
	}
	kind := answerKind(a)
	switch kind {
	case "redirect":
		w.Header().Set("cache-control", "no-store")
		http.Redirect(w, r, a.Location, answerStatus(a))
	case "page":
		f.writePage(w, r, v, shownAnswer(a), answerStatus(a))
	default:
		writeReply(w, dataReply(a))
	}
}

func writeReply(w http.ResponseWriter, out reply) {
	w.Header().Set("content-type", out.contentType)
	w.Header().Set("cache-control", out.cacheControl)
	w.WriteHeader(out.status)
	_, _ = w.Write(out.body)
}

func (f *front) writePage(w http.ResponseWriter, r *http.Request, v Visitor, a Answer, asked int) {
	theme, err := f.theme()
	if err != nil {
		f.oneMoment(w, err)
		return
	}
	body, err := theme.Render("shop", f.view(v, a, theme))
	if err != nil {
		f.oneMoment(w, err)
		return
	}
	w.Header().Set("content-type", "text/html; charset=utf-8")
	w.Header().Set("cache-control", pageCache(a.Frame.Noindex, v.Ask.Preview, IsStaff(requestOf(r).Headers)))
	w.WriteHeader(asked)
	send(w, r, body)
}

type homePage struct {
	page  ContentPage
	found bool
}

func (f *front) view(v Visitor, a Answer, theme Theme) View {
	carts := make(chan Cart, 1)
	categories := make(chan []Category, 1)
	menus := make(chan Menus, 1)
	homes := make(chan homePage, 1)
	go func() { c, _, _ := v.API.Cart(v.Ctx, v.Cart); carts <- c }()
	go func() { c, _ := v.API.Categories(v.Ctx); categories <- c }()
	go func() { menus <- v.Content.Menus(v.Ctx, v.Ask) }()
	needsHome := a.Frame.Image == ""
	go v.sendHome(needsHome, homes)
	cart, cats, menu, home := <-carts, <-categories, <-menus, <-homes
	image := ShareImage(v.Origin, shareSource(a.Frame, home.page, home.found))
	return BuildView(v, a, ViewParts{Cart: cart, Categories: cats, Menus: menu, Home: home.page, HasHome: home.found, CSS: theme.CSS(), Query: v.URL.Query(), Image: image})
}

func (v Visitor) sendHome(needed bool, to chan<- homePage) {
	if !needed {
		to <- homePage{}
		return
	}
	p, ok, _ := v.Content.PageAt(v.Ctx, v.Ask, "/")
	to <- homePage{p, ok}
}

func (f *front) oneMoment(w http.ResponseWriter, err error) {
	slog.Error("page failed", "error", err.Error())
	w.Header().Set("content-type", "text/html; charset=utf-8")
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("retry-after", "15")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = io.WriteString(w, oneMomentPage)
}

func withHealth(h http.Handler, ready http.HandlerFunc) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/ready", ready)
	mux.Handle("/", h)
	return mux
}

func migrate(ctx context.Context, cfg Config) error {
	shared := cfg.Engine != ""
	if shared {
		slog.Info("Whisk's commerce engine migrates and sets up the shop as it opens it.")
		return nil
	}
	return migrateWith(ctx, cfg.EngineBin)
}

func migrateWith(ctx context.Context, engine string) error {
	present := isFile(engine)
	if !present {
		return engineMissing(engine)
	}
	cmd := exec.CommandContext(ctx, engine, "migrate") //nolint:gosec
	cmd.Env = slices.Concat(os.Environ(), []string{"SHOP_STEP=migrate"})
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
