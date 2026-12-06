package main

import (
	"crypto/subtle"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type loginGate struct {
	mu sync.Mutex
	m  map[string]*failState
}

type failState struct {
	fails []time.Time
	until time.Time
}

func (g *loginGate) locked(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	st := g.m[ip]
	return st != nil && time.Now().Before(st.until)
}

func (g *loginGate) fail(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.m == nil {
		g.m = map[string]*failState{}
	}
	st := g.m[ip]
	if st == nil {
		st = &failState{}
		g.m[ip] = st
	}
	now := time.Now()
	cut := now.Add(-10 * time.Minute)
	keep := st.fails[:0]
	for _, t := range st.fails {
		if t.After(cut) {
			keep = append(keep, t)
		}
	}
	st.fails = append(keep, now)
	if len(st.fails) >= 8 {
		st.until = now.Add(15 * time.Minute)
		st.fails = nil
	}
}

func (g *loginGate) reset(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.m, ip)
}

func (s *server) admin(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; img-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
	switch {
	case r.URL.Path == "/admin/login" && r.Method == http.MethodPost:
		s.adminLogin(w, r)
	case r.URL.Path == "/admin/logout" && r.Method == http.MethodPost:
		s.adminLogout(w, r)
	case r.URL.Path == "/admin/api/stats" && r.Method == http.MethodGet:
		s.adminStats(w, r)
	case r.URL.Path == "/admin/api/logs" && r.Method == http.MethodGet:
		s.adminLogs(w, r)
	case r.URL.Path == "/admin/export.csv" && r.Method == http.MethodGet:
		s.adminExport(w, r)
	case r.URL.Path == "/admin/api/settings" && r.Method == http.MethodPost:
		s.adminSettings(w, r)
	case r.URL.Path == "/admin/api/password" && r.Method == http.MethodPost:
		s.adminPassword(w, r)
	case (r.URL.Path == "/admin" || r.URL.Path == "/admin/") && r.Method == http.MethodGet:
		s.adminPage(w, r, "screen")
	case r.URL.Path == "/admin/logs" && r.Method == http.MethodGet:
		s.adminPage(w, r, "logs")
	case r.URL.Path == "/admin/settings" && r.Method == http.MethodGet:
		s.adminPage(w, r, "settings")
	default:
		http.NotFound(w, r)
	}
}

func (s *server) adminPage(w http.ResponseWriter, r *http.Request, page string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	sess, ok := s.currentSession(r)
	if !ok {
		if page != "screen" {
			http.Redirect(w, r, "/admin/", http.StatusSeeOther)
			return
		}
		_, _ = w.Write([]byte(loginHTML("")))
		return
	}
	_, _ = w.Write(adminHTML(page, sess.CSRF))
}

func (s *server) currentSession(r *http.Request) (session, bool) {
	c, err := r.Cookie("ipcard_admin")
	if err != nil || c.Value == "" || s.logs == nil {
		return session{}, false
	}
	return s.logs.Session(c.Value)
}

func (s *server) requireAdmin(w http.ResponseWriter, r *http.Request) (session, bool) {
	sess, ok := s.currentSession(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未登录"})
		return session{}, false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		tok := r.Header.Get("X-CSRF")
		if tok == "" {
			_ = r.ParseForm()
			tok = r.Form.Get("csrf")
		}
		if subtle.ConstantTimeCompare([]byte(tok), []byte(sess.CSRF)) != 1 {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "校验失败"})
			return session{}, false
		}
	}
	return sess, true
}

func (s *server) adminLogin(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	ip := clientIPString(r)
	if s.gate.locked(ip) {
		s.logs.Audit(ip, "", "login_lock", "")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(loginHTML("尝试过多，请 15 分钟后再试")))
		return
	}
	user := strings.TrimSpace(r.Form.Get("username"))
	pass := r.Form.Get("password")
	cfg := s.cfg.get()
	okUser := subtle.ConstantTimeCompare([]byte(user), []byte(cfg.Username)) == 1
	if err := bcrypt.CompareHashAndPassword([]byte(cfg.PasswordHash), []byte(pass)); err != nil || !okUser {
		s.gate.fail(ip)
		s.logs.Audit(ip, user, "login_fail", "")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(loginHTML("账号或密码错误")))
		return
	}
	s.gate.reset(ip)
	id, err := randomHex(32)
	if err != nil {
		http.Error(w, "session", http.StatusInternalServerError)
		return
	}
	csrf, err := randomHex(16)
	if err != nil {
		http.Error(w, "session", http.StatusInternalServerError)
		return
	}
	hours := cfg.SessionHours
	if hours < 1 {
		hours = 12
	}
	s.logs.PutSession(id, session{User: cfg.Username, CSRF: csrf, Expires: time.Now().Add(time.Duration(hours) * time.Hour)})
	http.SetCookie(w, &http.Cookie{
		Name:     "ipcard_admin",
		Value:    id,
		Path:     "/admin",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   requestHTTPS(r),
		MaxAge:   hours * 3600,
	})
	s.logs.Audit(ip, cfg.Username, "login_ok", "")
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *server) adminLogout(w http.ResponseWriter, r *http.Request) {
	if sess, ok := s.requireAdmin(w, r); ok {
		if c, err := r.Cookie("ipcard_admin"); err == nil {
			s.logs.DropSession(c.Value)
		}
		s.logs.Audit(clientIPString(r), sess.User, "logout", "")
	} else {
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "ipcard_admin", Value: "", Path: "/admin", MaxAge: -1, HttpOnly: true})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *server) adminStats(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	start, end := statsWindow(r)
	out, err := s.logs.Stats(start, end)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "查询失败"})
		return
	}
	cfg := s.cfg.get()
	out["retention_days"] = cfg.RetentionDays
	out["session_hours"] = cfg.SessionHours
	out["log_enabled"] = cfg.LogEnabled
	out["username"] = cfg.Username
	out["db_bytes"] = s.logs.dbBytes()
	writeJSON(w, http.StatusOK, out)
}

func (s *server) adminLogs(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	f := parseFilter(r, false)
	if f.Flat || r.URL.Query().Get("grouped") == "0" {
		rows, total, err := s.logs.Query(f)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "查询失败"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"total": total, "hits": total, "page": f.Page, "size": f.Size, "grouped": false, "rows": rows,
		})
		return
	}
	rows, groups, hits, err := s.logs.QueryGrouped(f, groupGapParam(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "查询失败"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"total": groups, "hits": hits, "page": f.Page, "size": f.Size, "grouped": true, "rows": rows,
	})
}

func (s *server) adminExport(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	f := parseFilter(r, true)
	rows, _, err := s.logs.Query(f)
	if err != nil {
		http.Error(w, "查询失败", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="ipcard-logs.csv"`)
	cw := csv.NewWriter(w)
	header := append([]string{"id"}, visitCols...)
	_ = cw.Write(header)
	for _, row := range rows {
		_ = cw.Write(visitCSV(row))
	}
	cw.Flush()
}

func (s *server) adminSettings(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		RetentionDays int  `json:"retention_days"`
		SessionHours  int  `json:"session_hours"`
		LogEnabled    bool `json:"log_enabled"`
	}
	if !decodeAdminBody(w, r, &body) {
		return
	}
	if body.RetentionDays < 1 || body.RetentionDays > 730 || body.SessionHours < 1 || body.SessionHours > 168 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "保留天数或登录有效期超出范围"})
		return
	}
	cfg := s.cfg.get()
	cfg.RetentionDays = body.RetentionDays
	cfg.SessionHours = body.SessionHours
	cfg.LogEnabled = body.LogEnabled
	if err := s.cfg.save(cfg); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存失败"})
		return
	}
	s.logs.Audit(clientIPString(r), sess.User, "settings", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *server) adminPassword(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		Current  string `json:"current"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeAdminBody(w, r, &body) {
		return
	}
	cfg := s.cfg.get()
	if bcrypt.CompareHashAndPassword([]byte(cfg.PasswordHash), []byte(body.Current)) != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "当前密码不正确"})
		return
	}
	user := strings.TrimSpace(body.Username)
	next := body.Password
	if user == "" && next == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "没有要修改的内容"})
		return
	}
	changed := false
	if user != "" && user != cfg.Username {
		if !validAdminUser(user) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "账号需为 3-32 位字母、数字、._-"})
			return
		}
		cfg.Username = user
		changed = true
	}
	if next != "" {
		if len(next) < 8 || len(next) > 128 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "新密码至少 8 位"})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存失败"})
			return
		}
		cfg.PasswordHash = string(hash)
		changed = true
	}
	if err := s.cfg.save(cfg); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存失败"})
		return
	}
	s.logs.Audit(clientIPString(r), sess.User, "password", "")
	if changed {
		if c, err := r.Cookie("ipcard_admin"); err == nil {
			s.logs.DropSession(c.Value)
		}
		http.SetCookie(w, &http.Cookie{Name: "ipcard_admin", Value: "", Path: "/admin", MaxAge: -1, HttpOnly: true})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "relogin": changed})
}

func decodeAdminBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "参数错误"})
		return false
	}
	return true
}

func validAdminUser(user string) bool {
	if len(user) < 3 || len(user) > 32 {
		return false
	}
	for _, c := range user {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '.', c == '_', c == '-':
		default:
			return false
		}
	}
	return true
}

func parseFilter(r *http.Request, export bool) logFilter {
	q := r.URL.Query()
	f := logFilter{
		IP:      clip(q.Get("ip"), 80),
		Country: clip(q.Get("country"), 80),
		Path:    clip(q.Get("path"), 200),
		Device:  clip(q.Get("device"), 40),
		Browser: clip(q.Get("browser"), 40),
		Lang:    clip(q.Get("lang"), 32),
		Bot:     clip(q.Get("bot"), 1),
		Q:       clip(q.Get("q"), 120),
		From:    parseTimeMS(q.Get("from")),
		To:      parseTimeMS(q.Get("to")),
		Page:    atoiDefault(q.Get("page"), 1),
		Size:    atoiDefault(q.Get("size"), 40),
		Sort:    sortMode(q.Get("sort")),
		Flat:    q.Get("flat") == "1",
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if export {
		f.Page = 1
		f.Size = 20000
		f.Flat = true
	} else if f.Size < 1 || f.Size > 200 {
		f.Size = 40
	}
	return f
}

func groupGapParam(r *http.Request) int64 {
	switch r.URL.Query().Get("gap") {
	case "1":
		return 60 * 1000
	case "30":
		return 30 * 60 * 1000
	default:
		return defaultGroupGapMS
	}
}

func statsWindow(r *http.Request) (int64, int64) {
	end := time.Now().UnixMilli()
	if from := parseTimeMS(r.URL.Query().Get("from")); from > 0 {
		to := parseTimeMS(r.URL.Query().Get("to"))
		if to <= from {
			to = end
		}
		return from, to + 1
	}
	switch r.URL.Query().Get("range") {
	case "1h":
		return end - time.Hour.Milliseconds(), end
	case "7d":
		return end - 7*24*time.Hour.Milliseconds(), end
	case "30d":
		return end - 30*24*time.Hour.Milliseconds(), end
	default:
		return end - 24*time.Hour.Milliseconds(), end
	}
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n]
	}
	return s
}

func parseTimeMS(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	return 0
}

func atoiDefault(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}

func visitCSV(v visitRow) []string {
	args := v.insertArgs()
	out := make([]string, 0, len(args)+1)
	out = append(out, strconv.FormatInt(v.ID, 10))
	for _, a := range args {
		out = append(out, fmtAny(a))
	}
	return out
}

func fmtAny(a any) string {
	switch t := a.(type) {
	case string:
		return t
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case uint:
		return strconv.FormatUint(uint64(t), 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func requestHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		return true
	}
	if strings.Contains(strings.ToLower(r.Header.Get("CF-Visitor")), `"https"`) {
		return true
	}
	return false
}

func clientIPString(r *http.Request) string {
	if ip := clientIP(r); ip != nil {
		return ip.String()
	}
	return ""
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func schemeOf(r *http.Request) string {
	if requestHTTPS(r) {
		return "https"
	}
	if r.URL != nil && r.URL.Scheme != "" {
		return r.URL.Scheme
	}
	return "http"
}

func queryOf(u *url.URL) string {
	if u == nil {
		return ""
	}
	return u.RawQuery
}
