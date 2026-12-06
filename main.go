package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/crypto/acme/autocert"
)

type server struct {
	db      *geoDB
	png     *pngCache
	logs    *visitLog
	cfg     *configStore
	gate    loginGate
	probeV4 string
	probeV6 string
	limit   rateMap
}

func main() {
	addr := flag.String("addr", ":80", "HTTP listen address")
	tlsAddr := flag.String("tls", ":443", "HTTPS listen address; used only with -tls-hosts")
	tlsHosts := flag.String("tls-hosts", "", "comma-separated names for a direct Let's Encrypt certificate; empty keeps TLS off")
	dataDir := flag.String("data", "/opt/ipcard/data", "config, logs, and certificates")
	cityPath := flag.String("city", "", "GeoLite2-City.mmdb; default is <data>/GeoLite2-City.mmdb")
	asnPath := flag.String("asn", "", "GeoLite2-ASN.mmdb; default is <data>/GeoLite2-ASN.mmdb")
	probeV4 := flag.String("probe-v4", "", "IPv4 origin of this service, for example https://v4.example.com")
	probeV6 := flag.String("probe-v6", "", "IPv6 origin of this service, for example https://v6.example.com")
	demo := flag.String("demo", "", "write a sample PNG to this path and exit")
	lookup := flag.String("lookup", "", "print JSON for an IP and exit")
	flag.Parse()

	if *cityPath == "" {
		*cityPath = filepath.Join(*dataDir, "GeoLite2-City.mmdb")
	}
	if *asnPath == "" {
		*asnPath = filepath.Join(*dataDir, "GeoLite2-ASN.mmdb")
	}

	db, err := openGeo(*cityPath, *asnPath)
	if err != nil && *demo == "" && *lookup == "" {
		log.Fatalf("geo database: %v", err)
	}
	if db != nil {
		defer db.Close()
	}
	if *lookup != "" {
		ip := net.ParseIP(*lookup)
		info := db.lookup(ip, langEN)
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(info)
		return
	}
	if *demo != "" {
		v4 := db.lookup(net.ParseIP("8.8.8.8"), langEN)
		v6 := db.lookup(net.ParseIP("2001:4860:4860::8888"), langEN)
		b, err := renderCard(&v4, &v6, langEN)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(*demo, b, 0o644); err != nil {
			log.Fatal(err)
		}
		return
	}

	cfg, err := openConfig(*dataDir)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	logs, err := openVisitLog(filepath.Join(*dataDir, "logs.db"))
	if err != nil {
		log.Fatalf("logs: %v", err)
	}
	defer logs.Close()

	app := &server{
		db:      db,
		png:     newPNGCache(256, 30*time.Minute),
		logs:    logs,
		cfg:     cfg,
		probeV4: probeURL(*probeV4),
		probeV6: probeURL(*probeV6),
	}
	logs.Purge(cfg.get().RetentionDays)

	mux := http.NewServeMux()
	mux.HandleFunc("/", app.home)
	mux.HandleFunc("/ip.png", app.ipPNG)
	mux.HandleFunc("/dual.png", app.dualPNG)
	mux.HandleFunc("/json", app.jsonInfo)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("User-agent: *\nDisallow: /admin\n"))
	})
	mux.HandleFunc("/admin", app.admin)
	mux.HandleFunc("/admin/", app.admin)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				logs.Purge(cfg.get().RetentionDays)
			}
		}
	}()

	var certMgr *autocert.Manager
	hosts := splitHosts(*tlsHosts)
	if len(hosts) > 0 {
		certMgr = &autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			Cache:      autocert.DirCache(filepath.Join(*dataDir, "certs")),
			HostPolicy: autocert.HostWhitelist(hosts...),
		}
	}
	handler := app.wrap(mux)
	if certMgr != nil {
		handler = certMgr.HTTPHandler(handler)
	}
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 2)
	go func() {
		log.Printf("http %s", *addr)
		errCh <- httpSrv.ListenAndServe()
	}()
	var tlsSrv *http.Server
	if certMgr != nil && strings.TrimSpace(*tlsAddr) != "" {
		// TLSConfig advertises the ACME TLS-ALPN name. A config that only
		// sets GetCertificate rejects that challenge, and port 80 is not
		// always the path that can answer the other one.
		tlsCfg := certMgr.TLSConfig()
		tlsCfg.MinVersion = tls.VersionTLS12
		tlsSrv = &http.Server{
			Addr:              *tlsAddr,
			Handler:           app.wrap(mux),
			TLSConfig:         tlsCfg,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		go func() {
			log.Printf("https %s", *tlsAddr)
			errCh <- tlsSrv.ListenAndServeTLS("", "")
		}()
	}
	select {
	case <-ctx.Done():
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}
	shut, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shut)
	if tlsSrv != nil {
		_ = tlsSrv.Shutdown(shut)
	}
}

func (s *server) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		mark := &reqMark{}
		r = r.WithContext(context.WithValue(r.Context(), markKey{}, mark))
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		s.record(r, sw, time.Since(start), mark.Cache)
	})
}

func (s *server) allow(w http.ResponseWriter, r *http.Request) bool {
	ip := clientIPString(r)
	if ip == "" {
		ip = r.RemoteAddr
	}
	if s.limit.allow(ip, 120) {
		return true
	}
	http.Error(w, "too many requests", http.StatusTooManyRequests)
	return false
}

func (s *server) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodOptions {
		cors(w, r)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	noStore(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", s.pageCSP())
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if _, err := w.Write(renderPage(detectLang(r), s.probeV4, s.probeV6)); err != nil {
		log.Printf("page: %v", err)
	}
}

func (s *server) ipPNG(w http.ResponseWriter, r *http.Request) {
	if !s.publicMethod(w, r) {
		return
	}
	lg := detectLang(r)
	info := s.db.lookup(clientIP(r), lg)
	var v4, v6 *Info
	if info.Version == 6 {
		v6 = &info
	} else {
		v4 = &info
	}
	s.writePNG(w, r, "ip\x00"+string(lg)+"\x00"+info.IP, v4, v6, lg)
}

func (s *server) dualPNG(w http.ResponseWriter, r *http.Request) {
	if !s.publicMethod(w, r) {
		return
	}
	lg := detectLang(r)
	v4ip := parseIP(r.URL.Query().Get("v4"))
	v6ip := parseIP(r.URL.Query().Get("v6"))
	if v4ip == nil || v4ip.To4() == nil || v6ip == nil || v6ip.To4() != nil {
		http.Error(w, "need public v4 and v6", http.StatusBadRequest)
		return
	}
	a := s.db.lookup(v4ip, lg)
	b := s.db.lookup(v6ip, lg)
	s.writePNG(w, r, "dual\x00"+string(lg)+"\x00"+a.IP+"\x00"+b.IP, &a, &b, lg)
}

func (s *server) jsonInfo(w http.ResponseWriter, r *http.Request) {
	if !s.publicMethod(w, r) {
		return
	}
	lg := detectLang(r)
	info := s.db.lookup(clientIP(r), lg)
	writeJSON(w, http.StatusOK, info)
}

func (s *server) publicMethod(w http.ResponseWriter, r *http.Request) bool {
	if !s.allow(w, r) {
		return false
	}
	noStore(w)
	cors(w, r)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func (s *server) writePNG(w http.ResponseWriter, r *http.Request, key string, v4, v6 *Info, lg lang) {
	b, err := s.cachedPNG(r, key, func() ([]byte, error) {
		return renderCard(v4, v6, lg)
	})
	if err != nil {
		http.Error(w, "image", http.StatusInternalServerError)
		log.Printf("png: %v", err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(b)
}

func (s *server) cachedPNG(r *http.Request, key string, build func() ([]byte, error)) ([]byte, error) {
	if b, ok := s.png.get(key); ok {
		setCacheMark(r, "hit")
		return b, nil
	}
	setCacheMark(r, "miss")
	b, err := build()
	if err != nil {
		return nil, err
	}
	s.png.set(key, b)
	return b, nil
}

func (s *server) pageCSP() string {
	connect := "'self'"
	for _, raw := range []string{s.probeV4, s.probeV6} {
		if raw != "" {
			connect += " " + raw
		}
	}
	return "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src " + connect + "; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
}

func (s *server) record(r *http.Request, sw *statusWriter, dur time.Duration, cache string) {
	if s.logs == nil || s.cfg == nil || !s.cfg.get().LogEnabled {
		return
	}
	path := r.URL.Path
	if strings.HasPrefix(path, "/admin") || path == "/healthz" || path == "/robots.txt" || r.Method == http.MethodOptions {
		return
	}
	if path != "/" && path != "/ip.png" && path != "/json" && path != "/dual.png" {
		return
	}
	ip := clientIP(r)
	edge := remoteIP(r.RemoteAddr)
	lg := detectLang(r)
	info := s.db.lookup(ip, lg)
	ua := clip(r.UserAgent(), 512)
	parsed := parseClient(ua, r.Header.Get("Sec-CH-UA-Mobile"), r.Header.Get("Sec-CH-UA-Platform"))
	via := 0
	if fromCloudflare(edge) {
		via = 1
	}
	bot := 0
	if parsed.Bot {
		bot = 1
	}
	priv := 0
	if info.Private {
		priv = 1
	}
	status := sw.status
	if status == 0 {
		status = http.StatusOK
	}
	s.logs.Add(visitRow{
		TS:             time.Now().UnixMilli(),
		IP:             info.IP,
		Version:        info.Version,
		Private:        priv,
		Method:         r.Method,
		Scheme:         schemeOf(r),
		Host:           clip(r.Host, 200),
		Path:           path,
		Query:          clip(r.URL.RawQuery, 500),
		Status:         status,
		Bytes:          sw.n,
		DurMS:          int(dur / time.Millisecond),
		Lang:           string(lg),
		Referer:        clip(r.Referer(), 500),
		Origin:         clip(r.Header.Get("Origin"), 300),
		UA:             ua,
		Browser:        parsed.Browser,
		BrowserVer:     parsed.BrowserVer,
		OS:             parsed.OS,
		OSVer:          parsed.OSVer,
		Device:         parsed.Device,
		Bot:            bot,
		BotName:        parsed.BotName,
		AcceptLang:     clip(r.Header.Get("Accept-Language"), 200),
		EdgeIP:         ipString(edge),
		CFRay:          clip(r.Header.Get("CF-Ray"), 80),
		CFCountry:      clip(r.Header.Get("CF-IPCountry"), 8),
		CFColo:         clip(colo(r.Header.Get("CF-Ray")), 8),
		ViaCF:          via,
		Country:        info.Country,
		CountryCode:    info.CountryCode,
		Region:         info.Region,
		City:           info.City,
		Usage:          info.Usage,
		Registered:     info.RegisteredCode,
		RegisteredName: info.Registered,
		RegisteredCode: info.RegisteredCode,
		ASN:            info.ASN,
		Org:            info.Org,
		Lat:            info.Latitude,
		Lon:            info.Longitude,
		AccuracyKM:     int(info.AccuracyKM),
		Timezone:       info.Timezone,
		Postal:         info.Postal,
		Continent:      info.Continent,
		QV4:            clip(r.URL.Query().Get("v4"), 80),
		QV6:            clip(r.URL.Query().Get("v6"), 80),
		SecDest:        clip(r.Header.Get("Sec-Fetch-Dest"), 40),
		SecSite:        clip(r.Header.Get("Sec-Fetch-Site"), 40),
		SecMode:        clip(r.Header.Get("Sec-Fetch-Mode"), 40),
		Cache:          cache,
		Extra:          "",
	})
}

func clientIP(r *http.Request) net.IP {
	remote := remoteIP(r.RemoteAddr)
	if fromCloudflare(remote) {
		if ip := parseIP(r.Header.Get("CF-Connecting-IP")); ip != nil && isPublic(ip) {
			return normalizeIP(ip)
		}
	}
	return normalizeIP(remote)
}

func noStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("CDN-Cache-Control", "no-store")
	w.Header().Set("Cloudflare-CDN-Cache-Control", "no-store")
}

func cors(w http.ResponseWriter, r *http.Request) {
	// Cloudflare appends its own Access-Control-Allow-Origin. A second copy
	// becomes "*, *" and the browser rejects the response.
	if r != nil && fromCloudflare(remoteIP(r.RemoteAddr)) {
		return
	}
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	h.Set("Access-Control-Allow-Headers", "Accept, Accept-Language")
	h.Set("Access-Control-Max-Age", "86400")
}

func probeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		log.Printf("ignore probe origin")
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func splitHosts(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func ipString(ip net.IP) string {
	if ip == nil {
		return ""
	}
	return ip.String()
}

func colo(ray string) string {
	if i := strings.LastIndex(ray, "-"); i >= 0 && i+1 < len(ray) {
		return ray[i+1:]
	}
	return ""
}

type rateSlot struct {
	n     int
	reset time.Time
}

type rateMap struct {
	mu sync.Mutex
	m  map[string]*rateSlot
}

func (r *rateMap) allow(ip string, limit int) bool {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.m == nil {
		r.m = map[string]*rateSlot{}
	}
	s := r.m[ip]
	if s == nil || now.After(s.reset) {
		r.m[ip] = &rateSlot{n: 1, reset: now.Add(time.Minute)}
		if len(r.m) > 10000 {
			for k, v := range r.m {
				if now.After(v.reset) {
					delete(r.m, k)
				}
			}
		}
		return true
	}
	s.n++
	return s.n <= limit
}

type pngEntry struct {
	b   []byte
	exp time.Time
}

type pngCache struct {
	mu  sync.Mutex
	m   map[string]pngEntry
	max int
	ttl time.Duration
}

func newPNGCache(max int, ttl time.Duration) *pngCache {
	return &pngCache{m: map[string]pngEntry{}, max: max, ttl: ttl}
}

func (c *pngCache) get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok || time.Now().After(e.exp) {
		delete(c.m, key)
		return nil, false
	}
	return e.b, true
}

func (c *pngCache) set(key string, b []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) >= c.max {
		for k := range c.m {
			delete(c.m, k)
			break
		}
	}
	c.m[key] = pngEntry{b: b, exp: time.Now().Add(c.ttl)}
}
