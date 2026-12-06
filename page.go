package main

import (
	"encoding/json"
	"html"
	"strings"
)

func renderPage(lg lang, probeV4, probeV6 string) []byte {
	msg, _ := json.Marshal(map[string]string{
		"probing": tr(lg, "probing"),
		"v4no":    tr(lg, "v4no"),
		"v6no":    tr(lg, "v6no"),
	})
	title := html.EscapeString(tr(lg, "pageTitle"))
	img := html.EscapeString(tr(lg, "imgapi"))
	jsn := html.EscapeString(tr(lg, "jsonapi"))
	code := html.EscapeString(string(lg))
	var b strings.Builder
	b.WriteString(`<!doctype html>
<html lang="`)
	b.WriteString(htmlLang(lg))
	b.WriteString(`">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex">
<title>`)
	b.WriteString(title)
	b.WriteString(`</title>
<style>
  :root { color-scheme: dark; }
  body {
    margin: 0; min-height: 100vh; display: flex; align-items: center; justify-content: center;
    background: #0c0f13; color: #e6ebf2;
    font: 16px/1.55 system-ui, "Noto Sans SC", "PingFang SC", "PingFang TC", "Microsoft YaHei", "Microsoft JhengHei", sans-serif;
  }
  main { width: min(800px, calc(100% - 28px)); padding: 28px 0 40px; }
  h1 { font-size: 22px; font-weight: 650; margin: 0 0 6px; letter-spacing: .04em; }
  #status { margin: 0 0 14px; color: #c5d0dc; font-size: 15px; min-height: 1.4em; word-break: break-all; }
  img { width: 100%; height: auto; display: block; border-radius: 22px; background: #121820; }
  .meta { margin: 14px 0 0; color: #8b97a6; font-size: 13px; }
  code { color: #e4b15c; font-family: ui-monospace, "JetBrains Mono", monospace; }
  a { color: inherit; }
</style>
</head>
<body>
<main>
  <h1>`)
	b.WriteString(title)
	b.WriteString(`</h1>
  <p id="status">`)
	b.WriteString(html.EscapeString(tr(lg, "probing")))
	b.WriteString(`</p>
  <img id="card" alt="`)
	b.WriteString(title)
	b.WriteString(`" src="/ip.png?lang=`)
	b.WriteString(code)
	b.WriteString(`">
  <p class="meta">`)
	b.WriteString(img)
	b.WriteString(` <a href="/ip.png?lang=`)
	b.WriteString(code)
	b.WriteString(`"><code>/ip.png</code></a> · `)
	b.WriteString(jsn)
	b.WriteString(` <a href="/json?lang=`)
	b.WriteString(code)
	b.WriteString(`"><code>/json</code></a><br>GeoLite2 Data created by MaxMind</p>
</main>
<script>
const LANG = `)
	b.Write(mustJSON(string(lg)))
	b.WriteString(`;
const MSG = `)
	b.Write(msg)
	b.WriteString(`;
const PROBE_V4 = `)
	b.Write(mustJSON(probeV4))
	b.WriteString(`;
const PROBE_V6 = `)
	b.Write(mustJSON(probeV6))
	b.WriteString(`;
const status = document.getElementById("status");
const img = document.getElementById("card");
function withLang(url) {
  return url + (url.indexOf("?") >= 0 ? "&" : "?") + "lang=" + encodeURIComponent(LANG);
}
function jsonURL(origin) {
  return origin.replace(/\/$/, "") + "/json?t=" + Date.now();
}
img.src = withLang("/ip.png?t=" + Date.now());
async function probe(url) {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), 4500);
  try {
    const res = await fetch(withLang(url), { signal: ctrl.signal, cache: "no-store", mode: "cors" });
    if (!res.ok) return null;
    return await res.json();
  } catch (e) {
    return null;
  } finally {
    clearTimeout(timer);
  }
}
(async () => {
  const [a, b] = await Promise.all([
    PROBE_V4 ? probe(jsonURL(PROBE_V4)) : Promise.resolve(null),
    PROBE_V6 ? probe(jsonURL(PROBE_V6)) : Promise.resolve(null)
  ]);
  const v4 = a && a.version === 4 ? a.ip : "";
  const v6 = b && b.version === 6 ? b.ip : "";
  status.textContent = (v4 ? "IPv4 " + v4 : MSG.v4no) + "    ·    " + (v6 ? "IPv6 " + v6 : MSG.v6no);
  if (!(v4 && v6)) return;
  const q = new URLSearchParams();
  q.set("v4", v4);
  q.set("v6", v6);
  q.set("lang", LANG);
  img.onerror = () => { img.onerror = null; img.src = withLang("/ip.png?t=" + Date.now()); };
  img.src = "/dual.png?" + q.toString();
})();
</script>
</body>
</html>
`)
	return []byte(b.String())
}

func mustJSON(s string) []byte {
	b, _ := json.Marshal(s)
	return b
}
