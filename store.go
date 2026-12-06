package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

type appConfig struct {
	Username      string `json:"username"`
	PasswordHash  string `json:"password_hash"`
	RetentionDays int    `json:"retention_days"`
	LogEnabled    bool   `json:"log_enabled"`
	SessionHours  int    `json:"session_hours"`
}

type configStore struct {
	mu   sync.Mutex
	path string
	cfg  appConfig
}

func (c *configStore) get() appConfig {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cfg
}

func (c *configStore) save(cfg appConfig) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := writeConfig(c.path, cfg); err != nil {
		return err
	}
	c.cfg = cfg
	return nil
}

func openConfig(dir string) (*configStore, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "config.json")
	st := &configStore{path: path}
	b, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		pass, err := randomPassword(18)
		if err != nil {
			return nil, err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		st.cfg = appConfig{
			Username:      "admin",
			PasswordHash:  string(hash),
			RetentionDays: 30,
			LogEnabled:    true,
			SessionHours:  12,
		}
		if err := writeConfig(path, st.cfg); err != nil {
			return nil, err
		}
		log.Printf("admin account created user=%s password=%s", st.cfg.Username, pass)
		return st, nil
	}
	if err := json.Unmarshal(b, &st.cfg); err != nil {
		return nil, err
	}
	if st.cfg.Username == "" {
		st.cfg.Username = "admin"
	}
	if st.cfg.RetentionDays < 1 || st.cfg.RetentionDays > 730 {
		st.cfg.RetentionDays = 30
	}
	if st.cfg.SessionHours < 1 || st.cfg.SessionHours > 168 {
		st.cfg.SessionHours = 12
	}
	return st, nil
}

func writeConfig(path string, cfg appConfig) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func randomPassword(n int) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, n)
	for i, v := range buf {
		out[i] = alphabet[int(v)%len(alphabet)]
	}
	return string(out), nil
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

type markKey struct{}

type reqMark struct {
	Cache string
}

func setCacheMark(r *http.Request, v string) {
	if r == nil {
		return
	}
	if m, ok := r.Context().Value(markKey{}).(*reqMark); ok && m != nil {
		m.Cache = v
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
	n      int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status != 0 {
		return
	}
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(b)
	s.n += n
	return n, err
}

var visitCols = []string{
	"ts", "ip", "version", "private", "method", "scheme", "host", "path", "query",
	"status", "bytes", "dur_ms", "lang", "referer", "origin", "ua", "browser", "browser_ver",
	"os", "os_ver", "device", "bot", "bot_name", "accept_lang", "edge_ip", "cf_ray", "cf_country",
	"cf_colo", "via_cf", "country", "country_code", "region", "city", "usage_zh", "registered",
	"registered_zh", "registered_code", "asn", "org", "lat", "lon", "accuracy_km", "timezone",
	"postal", "continent", "q_v4", "q_v6", "sec_dest", "sec_site", "sec_mode", "cache", "extra",
}

type visitRow struct {
	ID             int64   `json:"id"`
	TS             int64   `json:"ts"`
	IP             string  `json:"ip"`
	Version        int     `json:"version"`
	Private        int     `json:"private"`
	Method         string  `json:"method"`
	Scheme         string  `json:"scheme"`
	Host           string  `json:"host"`
	Path           string  `json:"path"`
	Query          string  `json:"query"`
	Status         int     `json:"status"`
	Bytes          int     `json:"bytes"`
	DurMS          int     `json:"dur_ms"`
	Lang           string  `json:"lang"`
	Referer        string  `json:"referer"`
	Origin         string  `json:"origin"`
	UA             string  `json:"ua"`
	Browser        string  `json:"browser"`
	BrowserVer     string  `json:"browser_ver"`
	OS             string  `json:"os"`
	OSVer          string  `json:"os_ver"`
	Device         string  `json:"device"`
	Bot            int     `json:"bot"`
	BotName        string  `json:"bot_name"`
	AcceptLang     string  `json:"accept_lang"`
	EdgeIP         string  `json:"edge_ip"`
	CFRay          string  `json:"cf_ray"`
	CFCountry      string  `json:"cf_country"`
	CFColo         string  `json:"cf_colo"`
	ViaCF          int     `json:"via_cf"`
	Country        string  `json:"country"`
	CountryCode    string  `json:"country_code"`
	Region         string  `json:"region"`
	City           string  `json:"city"`
	Usage          string  `json:"usage_zh"`
	Registered     string  `json:"registered"`
	RegisteredName string  `json:"registered_zh"`
	RegisteredCode string  `json:"registered_code"`
	ASN            uint    `json:"asn"`
	Org            string  `json:"org"`
	Lat            float64 `json:"lat"`
	Lon            float64 `json:"lon"`
	AccuracyKM     int     `json:"accuracy_km"`
	Timezone       string  `json:"timezone"`
	Postal         string  `json:"postal"`
	Continent      string  `json:"continent"`
	QV4            string  `json:"q_v4"`
	QV6            string  `json:"q_v6"`
	SecDest        string  `json:"sec_dest"`
	SecSite        string  `json:"sec_site"`
	SecMode        string  `json:"sec_mode"`
	Cache          string  `json:"cache"`
	Extra          string  `json:"extra"`
}

func (v visitRow) insertArgs() []any {
	return []any{
		v.TS, v.IP, v.Version, v.Private, v.Method, v.Scheme, v.Host, v.Path, v.Query,
		v.Status, v.Bytes, v.DurMS, v.Lang, v.Referer, v.Origin, v.UA, v.Browser, v.BrowserVer,
		v.OS, v.OSVer, v.Device, v.Bot, v.BotName, v.AcceptLang, v.EdgeIP, v.CFRay, v.CFCountry,
		v.CFColo, v.ViaCF, v.Country, v.CountryCode, v.Region, v.City, v.Usage, v.Registered,
		v.RegisteredName, v.RegisteredCode, v.ASN, v.Org, v.Lat, v.Lon, v.AccuracyKM, v.Timezone,
		v.Postal, v.Continent, v.QV4, v.QV6, v.SecDest, v.SecSite, v.SecMode, v.Cache, v.Extra,
	}
}

func init() {
	if n := len((visitRow{}).insertArgs()); n != len(visitCols) {
		panic(fmt.Sprintf("visit columns %d != args %d", len(visitCols), n))
	}
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS visits (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL DEFAULT 0,
  ip TEXT NOT NULL DEFAULT '',
  version INTEGER NOT NULL DEFAULT 0,
  private INTEGER NOT NULL DEFAULT 0,
  method TEXT NOT NULL DEFAULT '',
  scheme TEXT NOT NULL DEFAULT '',
  host TEXT NOT NULL DEFAULT '',
  path TEXT NOT NULL DEFAULT '',
  query TEXT NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 0,
  bytes INTEGER NOT NULL DEFAULT 0,
  dur_ms INTEGER NOT NULL DEFAULT 0,
  lang TEXT NOT NULL DEFAULT '',
  referer TEXT NOT NULL DEFAULT '',
  origin TEXT NOT NULL DEFAULT '',
  ua TEXT NOT NULL DEFAULT '',
  browser TEXT NOT NULL DEFAULT '',
  browser_ver TEXT NOT NULL DEFAULT '',
  os TEXT NOT NULL DEFAULT '',
  os_ver TEXT NOT NULL DEFAULT '',
  device TEXT NOT NULL DEFAULT '',
  bot INTEGER NOT NULL DEFAULT 0,
  bot_name TEXT NOT NULL DEFAULT '',
  accept_lang TEXT NOT NULL DEFAULT '',
  edge_ip TEXT NOT NULL DEFAULT '',
  cf_ray TEXT NOT NULL DEFAULT '',
  cf_country TEXT NOT NULL DEFAULT '',
  cf_colo TEXT NOT NULL DEFAULT '',
  via_cf INTEGER NOT NULL DEFAULT 0,
  country TEXT NOT NULL DEFAULT '',
  country_code TEXT NOT NULL DEFAULT '',
  region TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  usage_zh TEXT NOT NULL DEFAULT '',
  registered TEXT NOT NULL DEFAULT '',
  registered_zh TEXT NOT NULL DEFAULT '',
  registered_code TEXT NOT NULL DEFAULT '',
  asn INTEGER NOT NULL DEFAULT 0,
  org TEXT NOT NULL DEFAULT '',
  lat REAL NOT NULL DEFAULT 0,
  lon REAL NOT NULL DEFAULT 0,
  accuracy_km INTEGER NOT NULL DEFAULT 0,
  timezone TEXT NOT NULL DEFAULT '',
  postal TEXT NOT NULL DEFAULT '',
  continent TEXT NOT NULL DEFAULT '',
  q_v4 TEXT NOT NULL DEFAULT '',
  q_v6 TEXT NOT NULL DEFAULT '',
  sec_dest TEXT NOT NULL DEFAULT '',
  sec_site TEXT NOT NULL DEFAULT '',
  sec_mode TEXT NOT NULL DEFAULT '',
  cache TEXT NOT NULL DEFAULT '',
  extra TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_visits_ts ON visits(ts);
CREATE INDEX IF NOT EXISTS idx_visits_ip_ts ON visits(ip, ts);
`

type session struct {
	User    string
	CSRF    string
	Expires time.Time
}

type visitLog struct {
	db   *sql.DB
	path string
	mu   sync.Mutex
	sess map[string]session
}

func openVisitLog(path string) (*visitLog, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := execSchema(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := ensureColumns(db); err != nil {
		db.Close()
		return nil, err
	}
	return &visitLog{db: db, path: path, sess: map[string]session{}}, nil
}

func execSchema(db *sql.DB) error {
	for _, stmt := range strings.Split(schemaSQL, ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func ensureColumns(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(visits)`)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		have[name] = true
	}
	rows.Close()
	for _, col := range visitCols {
		if have[col] {
			continue
		}
		typ := "TEXT NOT NULL DEFAULT ''"
		switch col {
		case "ts", "version", "private", "status", "bytes", "dur_ms", "bot", "via_cf", "asn", "accuracy_km":
			typ = "INTEGER NOT NULL DEFAULT 0"
		case "lat", "lon":
			typ = "REAL NOT NULL DEFAULT 0"
		}
		if _, err := db.Exec("ALTER TABLE visits ADD COLUMN " + col + " " + typ); err != nil {
			return err
		}
	}
	return nil
}

func (l *visitLog) Close() {
	if l == nil || l.db == nil {
		return
	}
	_ = l.db.Close()
}

func (l *visitLog) Add(v visitRow) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	q := "INSERT INTO visits(" + strings.Join(visitCols, ",") + ") VALUES(" + strings.Repeat("?,", len(visitCols)-1) + "?)"
	if _, err := l.db.Exec(q, v.insertArgs()...); err != nil {
		log.Printf("visit insert: %v", err)
	}
}

func (l *visitLog) Purge(days int) {
	if l == nil || days < 1 {
		return
	}
	cut := time.Now().Add(-time.Duration(days) * 24 * time.Hour).UnixMilli()
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := l.db.Exec(`DELETE FROM visits WHERE ts < ?`, cut); err != nil {
		log.Printf("visit purge: %v", err)
	}
}

func (l *visitLog) PutSession(id string, s session) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sess[id] = s
}

func (l *visitLog) DropSession(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.sess, id)
}

func (l *visitLog) Session(id string) (session, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	s, ok := l.sess[id]
	if !ok || time.Now().After(s.Expires) {
		delete(l.sess, id)
		return session{}, false
	}
	return s, true
}

func (l *visitLog) Audit(ip, user, action, detail string) {
	log.Printf("audit ip=%s user=%s action=%s detail=%s", ip, user, action, detail)
}

type logFilter struct {
	IP, Country, Path, Device, Browser, Lang, Bot, Q string
	From, To                                         int64
	Page, Size                                       int
	Sort                                             string
	Flat                                             bool
}

func (f logFilter) order() string {
	if f.Sort == "first" {
		return "ASC"
	}
	return "DESC"
}

func (f logFilter) groupOrder() string {
	if f.Sort == "first" {
		return "a.ts0 ASC, a.first_id ASC"
	}
	return "a.ts1 DESC, a.last_id DESC"
}

func sortMode(s string) string {
	if s == "first" {
		return "first"
	}
	return "latest"
}

func (f logFilter) where() (string, []any) {
	var cond []string
	var args []any
	add := func(expr string, val any) {
		cond = append(cond, expr)
		args = append(args, val)
	}
	if f.From > 0 {
		add("ts>=?", f.From)
	}
	if f.To > 0 {
		add("ts<=?", f.To)
	}
	if f.IP != "" {
		if parseIP(f.IP) != nil {
			add("ip=?", f.IP)
		} else {
			add("ip LIKE ?", like(f.IP))
		}
	}
	if f.Country != "" {
		add("(country LIKE ? OR country_code LIKE ? OR city LIKE ?)", nil)
		args = args[:len(args)-1]
		p := like(f.Country)
		args = append(args, p, p, p)
		cond[len(cond)-1] = "(country LIKE ? OR country_code LIKE ? OR city LIKE ?)"
	}
	if f.Path != "" {
		add("path LIKE ?", like(f.Path))
	}
	if f.Device != "" {
		add("device=?", f.Device)
	}
	if f.Browser != "" {
		add("browser=?", f.Browser)
	}
	if f.Lang != "" {
		add("lang=?", f.Lang)
	}
	if f.Bot == "0" || f.Bot == "1" {
		add("bot=?", f.Bot)
	}
	if f.Q != "" {
		p := like(f.Q)
		cond = append(cond, "(ip LIKE ? OR org LIKE ? OR city LIKE ? OR country LIKE ? OR referer LIKE ? OR ua LIKE ? OR path LIKE ? OR CAST(asn AS TEXT) LIKE ?)")
		for i := 0; i < 8; i++ {
			args = append(args, p)
		}
	}
	if len(cond) == 0 {
		return "", nil
	}
	return "WHERE " + strings.Join(cond, " AND "), args
}

func like(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
	return "%" + s + "%"
}

func (l *visitLog) Query(f logFilter) ([]visitRow, int, error) {
	where, args := f.where()
	var total int
	if err := l.db.QueryRow("SELECT COUNT(*) FROM visits "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	qargs := append(append([]any{}, args...), f.Size, (f.Page-1)*f.Size)
	rows, err := l.db.Query("SELECT id,"+strings.Join(visitCols, ",")+" FROM visits "+where+" ORDER BY ts "+f.order()+", id "+f.order()+" LIMIT ? OFFSET ?", qargs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []visitRow
	for rows.Next() {
		v, err := scanVisit(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, v)
	}
	if out == nil {
		out = []visitRow{}
	}
	return out, total, rows.Err()
}

const defaultGroupGapMS int64 = 10 * 60 * 1000

type groupedHit struct {
	visitRow
	N     int      `json:"n"`
	TS0   int64    `json:"ts0"`
	TS1   int64    `json:"ts1"`
	Paths []string `json:"paths"`
}

func (l *visitLog) QueryGrouped(f logFilter, gapMS int64) ([]groupedHit, int, int, error) {
	if gapMS <= 0 {
		gapMS = defaultGroupGapMS
	}
	where, args := f.where()
	cte := `
WITH ordered AS (
  SELECT id, ip, ts, path,
    CASE
      WHEN ts - LAG(ts) OVER (PARTITION BY ip ORDER BY ts, id) > ? THEN 1
      ELSE 0
    END AS brk
  FROM visits ` + where + `
),
islands AS (
  SELECT id, ip, ts, path,
    SUM(brk) OVER (PARTITION BY ip ORDER BY ts, id) AS island
  FROM ordered
),
agg AS (
  SELECT ip, island,
    COUNT(*) AS n,
    MIN(ts) AS ts0,
    MAX(ts) AS ts1,
    GROUP_CONCAT(DISTINCT path) AS paths,
    MAX(id) AS last_id,
    MIN(id) AS first_id
  FROM islands
  GROUP BY ip, island
)
`
	head := append([]any{gapMS}, args...)
	var groups, hits int
	if err := l.db.QueryRow(cte+"SELECT COUNT(*), COALESCE(SUM(n),0) FROM agg", head...).Scan(&groups, &hits); err != nil {
		return nil, 0, 0, err
	}
	rep := "a.last_id"
	if f.Sort == "first" {
		rep = "a.first_id"
	}
	qargs := append(append([]any{}, head...), f.Size, (f.Page-1)*f.Size)
	rows, err := l.db.Query(cte+`
SELECT a.n, a.ts0, a.ts1, IFNULL(a.paths,''), v.id, `+qualified(visitCols, "v.")+`
FROM agg a JOIN visits v ON v.id = `+rep+`
ORDER BY `+f.groupOrder()+`
LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()
	var out []groupedHit
	for rows.Next() {
		var g groupedHit
		var paths string
		dest := append([]any{&g.N, &g.TS0, &g.TS1, &paths}, scanDest(&g.visitRow)...)
		if err := rows.Scan(dest...); err != nil {
			return nil, 0, 0, err
		}
		g.Paths = splitPaths(paths)
		out = append(out, g)
	}
	if out == nil {
		out = []groupedHit{}
	}
	return out, groups, hits, rows.Err()
}

func qualified(cols []string, alias string) string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = alias + c
	}
	return strings.Join(out, ",")
}

func splitPaths(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanVisit(rows rowScanner) (visitRow, error) {
	var v visitRow
	err := rows.Scan(scanDest(&v)...)
	return v, err
}

func scanDest(v *visitRow) []any {
	return []any{
		&v.ID, &v.TS, &v.IP, &v.Version, &v.Private, &v.Method, &v.Scheme, &v.Host, &v.Path, &v.Query,
		&v.Status, &v.Bytes, &v.DurMS, &v.Lang, &v.Referer, &v.Origin, &v.UA, &v.Browser, &v.BrowserVer,
		&v.OS, &v.OSVer, &v.Device, &v.Bot, &v.BotName, &v.AcceptLang, &v.EdgeIP, &v.CFRay, &v.CFCountry,
		&v.CFColo, &v.ViaCF, &v.Country, &v.CountryCode, &v.Region, &v.City, &v.Usage, &v.Registered,
		&v.RegisteredName, &v.RegisteredCode, &v.ASN, &v.Org, &v.Lat, &v.Lon, &v.AccuracyKM, &v.Timezone,
		&v.Postal, &v.Continent, &v.QV4, &v.QV6, &v.SecDest, &v.SecSite, &v.SecMode, &v.Cache, &v.Extra,
	}
}

type statPoint struct {
	T int64 `json:"t"`
	N int   `json:"n"`
}

type statName struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	K     string `json:"k"`
	N     int    `json:"n"`
	Label string `json:"label,omitempty"`
}

func (l *visitLog) Stats(start, end int64) (map[string]any, error) {
	where := "WHERE ts>=? AND ts<?"
	args := []any{start, end}
	var total, uniq, pages, images, bots int
	var bytes int64
	var avg float64
	if err := l.db.QueryRow(`SELECT COUNT(*), COUNT(DISTINCT ip), COALESCE(SUM(bytes),0), COALESCE(AVG(dur_ms),0),
		COALESCE(SUM(CASE WHEN path='/' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN path='/ip.png' OR path='/dual.png' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(bot),0)
		FROM visits `+where, args...).Scan(
		&total, &uniq, &bytes, &avg, &pages, &images, &bots); err != nil {
		return nil, err
	}
	span := end - start
	step := int64(time.Hour / time.Millisecond)
	if span > 48*step {
		step = int64(24 * time.Hour / time.Millisecond)
	}
	q := fmt.Sprintf("SELECT (ts/%d)*%d, COUNT(*) FROM visits %s GROUP BY ts/%d", step, step, where, step)
	rows, err := l.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	counts := map[int64]int{}
	for rows.Next() {
		var t int64
		var n int
		if err := rows.Scan(&t, &n); err != nil {
			rows.Close()
			return nil, err
		}
		counts[t] = n
	}
	rows.Close()
	var series []statPoint
	for t := (start / step) * step; t <= end; t += step {
		series = append(series, statPoint{T: t, N: counts[t]})
	}
	if series == nil {
		series = []statPoint{}
	}
	tops := func(col string) ([]statName, error) {
		rs, err := l.db.Query("SELECT "+col+", COUNT(*) c FROM visits "+where+" AND "+col+"!='' GROUP BY "+col+" ORDER BY c DESC LIMIT 8", args...)
		if err != nil {
			return nil, err
		}
		defer rs.Close()
		var out []statName
		for rs.Next() {
			var s statName
			if err := rs.Scan(&s.Name, &s.Count); err != nil {
				return nil, err
			}
			s.K = s.Name
			s.N = s.Count
			out = append(out, s)
		}
		if out == nil {
			out = []statName{}
		}
		return out, rs.Err()
	}
	countries, err := tops("country")
	if err != nil {
		return nil, err
	}
	browsers, err := tops("browser")
	if err != nil {
		return nil, err
	}
	paths, err := tops("path")
	if err != nil {
		return nil, err
	}
	orgs, err := tops("org")
	if err != nil {
		return nil, err
	}
	devices, err := tops("device")
	if err != nil {
		return nil, err
	}
	langs, err := tops("lang")
	if err != nil {
		return nil, err
	}
	refs, err := tops("referer")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"total":         total,
		"unique_ips":    uniq,
		"unique_ip":     uniq,
		"pages":         pages,
		"images":        images,
		"bots":          bots,
		"bytes":         bytes,
		"avg_ms":        int(avg),
		"series":        series,
		"hourly":        series,
		"countries":     countries,
		"devices":       devices,
		"browsers":      browsers,
		"langs":         langs,
		"paths":         paths,
		"orgs":          orgs,
		"referers":      refs,
		"top_countries": countries,
		"top_browsers":  browsers,
		"top_paths":     paths,
		"top_orgs":      orgs,
		"dropped":       0,
		"from":          start,
		"to":            end,
	}, nil
}

func (l *visitLog) dbBytes() int64 {
	if l == nil || l.path == "" {
		return 0
	}
	var n int64
	for _, name := range []string{l.path, l.path + "-wal", l.path + "-shm"} {
		if st, err := os.Stat(name); err == nil {
			n += st.Size()
		}
	}
	return n
}
