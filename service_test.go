package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestDetectLang(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?lang=zh-Hant", nil)
	if detectLang(r) != langHant {
		t.Fatal(detectLang(r))
	}
	r = httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Accept-Language", "fr;q=0.8, zh-CN;q=0.9, en;q=0.7")
	if detectLang(r) != langHans {
		t.Fatal(detectLang(r))
	}
	r.Header.Set("Accept-Language", "en")
	if detectLang(r) != langEN {
		t.Fatal(detectLang(r))
	}
	if tr(langHant, "pageTitle") == tr(langHans, "pageTitle") {
		t.Fatal("traditional title should differ")
	}
}

func TestParseClient(t *testing.T) {
	c := parseClient("Mozilla/5.0 (Linux; Android 14; Pixel) AppleWebKit/537.36 Chrome/120.0.0.0 Mobile Safari/537.36", "?1", "")
	if c.Browser != "Chrome" || c.OS != "Android" || c.Device != "mobile" || c.Bot {
		t.Fatalf("%+v", c)
	}
	b := parseClient("curl/8.5.0", "", "")
	if !b.Bot || b.BotName != "curl" {
		t.Fatalf("%+v", b)
	}
}

func TestRenderCard(t *testing.T) {
	v4 := &Info{IP: "203.0.113.10", Version: 4, Usage: "Example", Registered: "Example", AS: "AS64496", Org: "Documentation", Attribution: attribution}
	v6 := &Info{IP: "2001:db8:12:34::8", Version: 6, Usage: "示例地点", Registered: "示例", AS: "AS64496", Org: "文档网络", Latitude: 30.25, Longitude: 120.17, Timezone: "Asia/Shanghai", AccuracyKM: 20}
	b, err := renderCard(v4, v6, langHans)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("\x89PNG")) {
		t.Fatal("not png")
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != cardW || img.Bounds().Dy() < 400 {
		t.Fatalf("bounds %v", img.Bounds())
	}
}

func TestFullIPv6StaysOneLine(t *testing.T) {
	if err := loadFonts(); err != nil {
		t.Fatal(err)
	}
	ip := "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff"
	lines := wrapText(faceIP, ip, float64(cardW)-padX*2)
	if len(lines) != 1 || lines[0] != ip {
		t.Fatalf("ipv6 wrapped: %q", lines)
	}
	v4 := &Info{IP: "203.0.113.10", Version: 4, Usage: "Example", Registered: "Example", AS: "AS64496", Org: "Documentation"}
	v6 := &Info{IP: ip, Version: 6, Usage: "Example", Registered: "Example", AS: "AS64496", Org: "Documentation"}
	b, err := renderCard(v4, v6, langEN)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	chip, text := amberExtents(img)
	if chip[2]-chip[0] < 40 || text[2] <= text[0] {
		t.Fatalf("chip %v text %v", chip, text)
	}
	chipMid := (chip[1] + chip[3]) / 2
	textMid := (text[1] + text[3]) / 2
	if abs(textMid-chipMid) > 4 {
		t.Fatalf("badge text is off center: chip %v text %v", chip, text)
	}
}

func amberExtents(img image.Image) (chip, text [4]int) {
	b := img.Bounds()
	foundChip := false
	for y := b.Min.Y; y < b.Min.Y+160 && y < b.Max.Y; y++ {
		for x := b.Min.X + 500; x < b.Max.X; x++ {
			rr, gg, bb := rgb(img.At(x, y))
			if rr > 170 && gg > 90 && gg < 220 && bb < 140 && rr > bb+40 {
				grow(&chip, &foundChip, x, y)
			}
		}
	}
	if !foundChip {
		return chip, text
	}
	foundText := false
	for y := chip[1]; y <= chip[3]; y++ {
		for x := chip[0]; x <= chip[2]; x++ {
			rr, gg, bb := rgb(img.At(x, y))
			if rr > 210 && gg > 180 && bb > 120 && rr >= gg && rr > bb {
				grow(&text, &foundText, x, y)
			}
		}
	}
	return chip, text
}

func rgb(c color.Color) (int, int, int) {
	r, g, b, _ := c.RGBA()
	return int(r >> 8), int(g >> 8), int(b >> 8)
}

func grow(box *[4]int, found *bool, x, y int) {
	if !*found {
		*box = [4]int{x, y, x, y}
		*found = true
		return
	}
	if x < box[0] {
		box[0] = x
	}
	if y < box[1] {
		box[1] = y
	}
	if x > box[2] {
		box[2] = x
	}
	if y > box[3] {
		box[3] = y
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func TestClientIPTrustsCloudflareOnly(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "104.23.107.55:443"
	r.Header.Set("CF-Connecting-IP", "203.0.113.8")
	if got := clientIP(r).String(); got != "203.0.113.8" {
		t.Fatal(got)
	}
	r.RemoteAddr = "203.0.113.10:443"
	r.Header.Set("CF-Connecting-IP", "198.51.100.9")
	if got := clientIP(r).String(); got != "203.0.113.10" {
		t.Fatal(got)
	}
}

func TestCORSSkippedBehindCloudflare(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/json", nil)
	r.RemoteAddr = "172.68.15.137:80"
	h := httptest.NewRecorder()
	cors(h, r)
	if h.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("origin should not add a second CORS header")
	}
	r.RemoteAddr = "203.0.113.10:80"
	h = httptest.NewRecorder()
	cors(h, r)
	if h.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal(h.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestProbeURL(t *testing.T) {
	if probeURL("https://v4.example.com/json") != "https://v4.example.com" {
		t.Fatal(probeURL("https://v4.example.com/json"))
	}
	if probeURL("https://user:secret@v4.example.com") != "" {
		t.Fatal("credentials must be dropped")
	}
}

func TestVisitGroups(t *testing.T) {
	dir := t.TempDir()
	logs, err := openVisitLog(filepath.Join(dir, "logs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	base := time.Now().Add(-time.Hour).UnixMilli()
	add := func(ip string, ts int64, path, ref string) {
		logs.Add(visitRow{TS: ts, IP: ip, Method: "GET", Path: path, Referer: ref, Status: 200, Browser: "Chrome", Device: "desktop", Org: "Example Org", ASN: 64496, Country: "Example"})
	}
	add("203.0.113.4", base, "/ip.png", "https://news.example/a")
	add("203.0.113.4", base+30_000, "/", "")
	add("203.0.113.4", base+20*60_000, "/json", "https://other.example")
	add("203.0.113.9", base, "/", "")
	f := logFilter{Page: 1, Size: 20, Sort: "latest"}
	groups, nGroups, hits, err := logs.QueryGrouped(f, 10*60*1000)
	if err != nil {
		t.Fatal(err)
	}
	if nGroups != 3 || hits != 4 || len(groups) != 3 {
		t.Fatalf("groups %d hits %d len %d", nGroups, hits, len(groups))
	}
	flat := logFilter{Page: 1, Size: 20, IP: "203.0.113.4", From: base, To: base + 60_000, Sort: "latest"}
	rows, total, err := logs.Query(flat)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || rows[0].Referer == "" && rows[1].Referer == "" {
		t.Fatalf("detail %+v total %d", rows, total)
	}
}

func TestAdminLoginAndStats(t *testing.T) {
	dir := t.TempDir()
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-horse"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &configStore{path: filepath.Join(dir, "config.json"), cfg: appConfig{
		Username: "admin", PasswordHash: string(hash), RetentionDays: 30, LogEnabled: true, SessionHours: 12,
	}}
	if err := writeConfig(cfg.path, cfg.cfg); err != nil {
		t.Fatal(err)
	}
	logs, err := openVisitLog(filepath.Join(dir, "logs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	app := &server{db: nil, png: newPNGCache(8, time.Minute), logs: logs, cfg: cfg}
	ts := httptest.NewServer(app.wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/admin") {
			app.admin(w, r)
			return
		}
		app.home(w, r)
	})))
	defer ts.Close()

	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, err := client.Post(ts.URL+"/admin/login", "application/x-www-form-urlencoded", strings.NewReader("username=admin&password=wrong-password"))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatal(res.Status)
	}
	res, err = client.Post(ts.URL+"/admin/login", "application/x-www-form-urlencoded", strings.NewReader("username=admin&password=correct-horse"))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusSeeOther {
		t.Fatal(res.Status)
	}
	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == "ipcard_admin" {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("missing session")
	}
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/admin/api/stats?range=24h", nil)
	req.AddCookie(cookie)
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatal(res.Status)
	}
	page, _ := http.NewRequest(http.MethodGet, ts.URL+"/admin/logs", nil)
	page.AddCookie(cookie)
	res, err = client.Do(page)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatal(res.Status)
	}
	if !strings.Contains(string(body), "大屏") || !strings.Contains(string(body), "折叠") {
		t.Fatal("admin logs page is missing the dashboard chrome")
	}
	login, err := client.Get(ts.URL + "/admin/")
	if err != nil {
		t.Fatal(err)
	}
	loginBody, _ := io.ReadAll(login.Body)
	login.Body.Close()
	if !strings.Contains(string(loginBody), "管理登录") || !strings.Contains(string(loginBody), ">进入<") {
		t.Fatal("login page does not match")
	}
}

func TestPublicHandlers(t *testing.T) {
	app := &server{db: nil, png: newPNGCache(4, time.Minute), limit: rateMap{}}
	for _, path := range []string{"/", "/json", "/ip.png"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = "203.0.113.10:1234"
		req.Header.Set("Accept-Language", "zh-CN")
		rec := httptest.NewRecorder()
		switch path {
		case "/":
			app.home(rec, req)
		case "/json":
			app.jsonInfo(rec, req)
		default:
			app.ipPNG(rec, req)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %d", path, rec.Code)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/json", nil)
	req.RemoteAddr = "104.23.107.55:443"
	rec := httptest.NewRecorder()
	app.jsonInfo(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("cloudflare peer should not get a duplicate CORS header")
	}
}

func TestPageProbesJSON(t *testing.T) {
	html := string(renderPage(langEN, "https://v4.example.com", "https://v6.example.com"))
	if !strings.Contains(html, "https://v4.example.com") || !strings.Contains(html, "https://v6.example.com") {
		t.Fatal("probe origins were not rendered")
	}
	if strings.Contains(html, "password") {
		t.Fatal("page should not contain a password")
	}
	if !strings.Contains(html, "/json?t=") {
		t.Fatal("probe should request /json")
	}
}
