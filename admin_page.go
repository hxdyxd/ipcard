package main

import (
	"html"
	"strconv"
	"strings"
)

func loginHTML(msg string) string {
	err := ""
	if msg != "" {
		err = `<p class="err">` + html.EscapeString(msg) + `</p>`
	}
	return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<title>登录</title>
<style>` + adminCSS + `</style>
</head>
<body>
<main class="login">
  <form method="post" action="/admin/login" autocomplete="on">
    <h1>访客日志</h1>
    <p class="hint">这个地址没有放在首页上。</p>
    ` + err + `
    <label>用户名<input name="username" autocomplete="username" required></label>
    <label>密码<input name="password" type="password" autocomplete="current-password" required></label>
    <button type="submit">登录</button>
  </form>
</main>
</body>
</html>`
}

func adminHTML(page, csrf string, cfg appConfig) []byte {
	checked := ""
	if cfg.LogEnabled {
		checked = " checked"
	}
	body := ""
	switch page {
	case "logs":
		body = logsBody()
	case "settings":
		body = settingsBody(cfg, checked)
	default:
		body = dashBody()
	}
	var b strings.Builder
	b.WriteString(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<title>`)
	b.WriteString(html.EscapeString(pageTitle(page)))
	b.WriteString(`</title>
<style>`)
	b.WriteString(adminCSS)
	b.WriteString(`</style>
</head>
<body>
<header>
  <strong>ipcard</strong>
  <nav>
    <a href="/admin" data-page="dash">大屏</a>
    <a href="/admin/logs" data-page="logs">日志</a>
    <a href="/admin/settings" data-page="settings">配置</a>
  </nav>
  <form method="post" action="/admin/logout">
    <input type="hidden" name="csrf" value="`)
	b.WriteString(html.EscapeString(csrf))
	b.WriteString(`">
    <button type="submit" class="ghost">退出</button>
  </form>
</header>
<main data-page="`)
	b.WriteString(html.EscapeString(page))
	b.WriteString(`">`)
	b.WriteString(body)
	b.WriteString(`</main>
<script>
const CSRF = `)
	b.Write(mustJSON(csrf))
	b.WriteString(`;
const PAGE = `)
	b.Write(mustJSON(page))
	b.WriteString(`;
document.querySelectorAll("header nav a").forEach(a => {
  if (a.getAttribute("data-page") === PAGE) a.classList.add("on");
});
`)
	b.WriteString(adminJS)
	b.WriteString(`</script>
</body>
</html>`)
	return []byte(b.String())
}

func pageTitle(page string) string {
	switch page {
	case "logs":
		return "日志"
	case "settings":
		return "配置"
	default:
		return "大屏"
	}
}

func dashBody() string {
	return `<section class="toolbar">
  <select id="range">
    <option value="1h">近 1 小时</option>
    <option value="24h" selected>近 24 小时</option>
    <option value="7d">近 7 天</option>
    <option value="30d">近 30 天</option>
  </select>
</section>
<section class="cards" id="cards"></section>
<section class="panel"><h2>访问量</h2><div id="series" class="series"></div></section>
<section class="grid3">
  <div class="panel"><h2>地区</h2><div id="countries"></div></div>
  <div class="panel"><h2>浏览器</h2><div id="browsers"></div></div>
  <div class="panel"><h2>组织</h2><div id="orgs"></div></div>
</section>
<p class="err" id="err"></p>`
}

func logsBody() string {
	return `<section class="toolbar wrap">
  <input id="q" placeholder="搜索 IP / ASN / 组织 / 城市 / 来源">
  <input id="ip" placeholder="IP">
  <input id="path" placeholder="路径">
  <select id="device"><option value="">设备</option><option>desktop</option><option>mobile</option><option>tablet</option><option>bot</option></select>
  <select id="bot"><option value="">全部</option><option value="0">非机器人</option><option value="1">机器人</option></select>
  <select id="gap" title="同一 IP 间隔不超过此时长就收成一组">
    <option value="1">间隔 1 分钟</option>
    <option value="10" selected>间隔 10 分钟</option>
    <option value="30">间隔 30 分钟</option>
  </select>
  <select id="sort">
    <option value="latest" selected>最新访问优先</option>
    <option value="first">首次访问优先</option>
  </select>
  <button type="button" id="query">查询</button>
  <button type="button" id="export" class="ghost">导出 CSV</button>
</section>
<p class="hint" id="sum"></p>
<div class="tablewrap">
<table>
  <thead><tr><th>时间</th><th>IP</th><th>位置 / 组织</th><th>路径</th><th>设备</th><th>次数</th></tr></thead>
  <tbody id="rows"></tbody>
</table>
</div>
<div class="mobi" id="mobi"></div>
<p class="pager"><button type="button" id="prev" class="ghost">上一页</button> <span id="page"></span> <button type="button" id="next" class="ghost">下一页</button></p>
<p class="err" id="err"></p>`
}

func settingsBody(cfg appConfig, checked string) string {
	return `<section class="panel formgrid">
  <h2>日志和登录</h2>
  <form id="settings">
    <label>用户名<input name="username" value="` + html.EscapeString(cfg.Username) + `" required></label>
    <label>日志保留天数<input name="retention_days" type="number" min="1" max="730" value="` + strconv.Itoa(cfg.RetentionDays) + `"></label>
    <label>登录有效期（小时）<input name="session_hours" type="number" min="1" max="168" value="` + strconv.Itoa(cfg.SessionHours) + `"></label>
    <label class="check"><input name="log_enabled" type="checkbox" value="1"` + checked + `>记录公开页面访问</label>
    <button type="submit">保存</button>
    <p class="err" id="seterr"></p>
  </form>
</section>
<section class="panel formgrid">
  <h2>修改密码</h2>
  <form id="password">
    <label>当前密码<input name="current" type="password" autocomplete="current-password" required></label>
    <label>新密码<input name="password" type="password" autocomplete="new-password" minlength="10" required></label>
    <label>再输入一次<input name="confirm" type="password" autocomplete="new-password" minlength="10" required></label>
    <button type="submit">更新密码</button>
    <p class="err" id="pwerr"></p>
  </form>
</section>`
}

const adminCSS = `
:root { color-scheme: dark; }
* { box-sizing: border-box; }
body { margin: 0; background: #0e1318; color: #e7edf4; font: 15px/1.5 system-ui, "Noto Sans SC", "PingFang SC", sans-serif; }
header { display: flex; gap: 16px; align-items: center; padding: 14px 18px; border-bottom: 1px solid #243040; position: sticky; top: 0; background: #10161d; z-index: 2; }
header strong { letter-spacing: .08em; }
nav { display: flex; gap: 8px; flex: 1; }
nav a { color: #b7c3d1; text-decoration: none; padding: 6px 10px; border-radius: 8px; }
nav a.on { background: #1c2836; color: #fff; }
main { padding: 18px; max-width: 1200px; margin: 0 auto; }
button, input, select { font: inherit; color: inherit; background: #18222d; border: 1px solid #314152; border-radius: 8px; padding: 8px 10px; }
button { background: #d7b36a; color: #1b1408; border: 0; cursor: pointer; font-weight: 650; }
button.ghost { background: transparent; color: #d5deea; border: 1px solid #314152; }
label { display: flex; flex-direction: column; gap: 6px; margin: 10px 0; }
.login { max-width: 380px; margin: 12vh auto; }
.login h1 { margin: 0 0 6px; }
.hint { color: #93a0b0; margin: 8px 0; }
.err { color: #ffb4b4; min-height: 1.2em; }
.toolbar { display: flex; gap: 8px; align-items: center; margin-bottom: 14px; }
.toolbar.wrap { flex-wrap: wrap; }
.cards, .grid3 { display: grid; gap: 12px; }
.cards { grid-template-columns: repeat(4, 1fr); margin-bottom: 14px; }
.grid3 { grid-template-columns: repeat(3, 1fr); }
.panel, .stat { background: #141c25; border: 1px solid #243040; border-radius: 14px; padding: 14px; }
.stat b { display: block; font-size: 28px; margin-top: 4px; }
.stat span { color: #93a0b0; font-size: 13px; }
.series { display: flex; align-items: flex-end; gap: 3px; height: 120px; }
.series i { display: block; flex: 1; background: #d7b36a; border-radius: 3px 3px 0 0; min-height: 2px; }
.bar { display: grid; grid-template-columns: 1fr auto; gap: 8px; margin: 6px 0; }
.bar em { font-style: normal; height: 8px; margin-top: 6px; background: #243044; border-radius: 99px; display: block; }
.bar em b { display: block; height: 8px; background: #7eb6ff; border-radius: 99px; }
table { width: 100%; border-collapse: collapse; }
th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid #243040; vertical-align: top; }
th { color: #93a0b0; font-weight: 600; font-size: 13px; }
.tablewrap { overflow: auto; border: 1px solid #243040; border-radius: 14px; }
tr.group { cursor: pointer; }
tr.group:hover { background: #18222c; }
tr.kids td { background: #101820; }
.hit { padding: 8px 0; border-bottom: 1px solid #243040; }
.hit b { font-weight: 650; }
.muted { color: #93a0b0; }
.mobi { display: none; }
.pager { display: flex; gap: 10px; align-items: center; }
.formgrid { max-width: 520px; margin-bottom: 16px; }
.check { flex-direction: row; align-items: center; }
@media (max-width: 900px) {
  .cards, .grid3 { grid-template-columns: 1fr 1fr; }
  .tablewrap { display: none; }
  .mobi { display: block; }
  header { flex-wrap: wrap; }
}
@media (max-width: 640px) {
  .cards, .grid3 { grid-template-columns: 1fr; }
}
`

const adminJS = `
const $ = (id) => document.getElementById(id);
function esc(s) { return String(s == null ? "" : s).replace(/[&<>"']/g, c => ({ "&":"&amp;","<":"&lt;",">":"&gt;","\"":"&quot;","'":"&#39;" }[c])); }
function when(ms) { const d = new Date(ms); return d.toLocaleString(); }
async function api(url, opt) {
  opt = opt || {};
  opt.headers = Object.assign({ "X-CSRF": CSRF }, opt.headers || {});
  const res = await fetch(url, opt);
  const text = await res.text();
  let data = null;
  try { data = JSON.parse(text); } catch (e) { data = { error: text }; }
  if (!res.ok) throw new Error((data && data.error) || res.status);
  return data;
}
function names(list) {
  if (!list || !list.length) return "<p class='muted'>没有数据</p>";
  const max = Math.max.apply(null, list.map(x => x.count));
  return list.map(x => "<div class='bar'><span>" + esc(x.name) + "</span><span>" + x.count + "</span><em style='grid-column:1 / -1'><b style='width:" + Math.round(100 * x.count / max) + "%'></b></em></div>").join("");
}
async function loadDash() {
  try {
    const st = await api("/admin/api/stats?range=" + encodeURIComponent($("range").value));
    $("err").textContent = "";
    const cards = [
      ["访问", st.total],
      ["独立 IP", st.unique_ips],
      ["平均耗时 ms", st.avg_ms],
      ["响应字节", st.bytes]
    ];
    $("cards").innerHTML = cards.map(c => "<div class='stat'><span>" + c[0] + "</span><b>" + esc(c[1]) + "</b></div>").join("");
    const max = Math.max(1, ...st.series.map(p => p.n));
    $("series").innerHTML = st.series.map(p => "<i title='" + when(p.t) + " " + p.n + "' style='height:" + Math.max(2, Math.round(110 * p.n / max)) + "px'></i>").join("");
    $("countries").innerHTML = names(st.top_countries);
    $("browsers").innerHTML = names(st.top_browsers);
    $("orgs").innerHTML = names(st.top_orgs);
  } catch (e) { $("err").textContent = e.message; }
}
let page = 1;
function logParams(flat) {
  const p = new URLSearchParams();
  ["q","ip","path","device","bot"].forEach(id => { if ($(id) && $(id).value) p.set(id, $(id).value); });
  p.set("gap", $("gap").value);
  p.set("sort", $("sort").value);
  p.set("page", String(page));
  if (flat) p.set("flat", "1");
  return p;
}
function hitLine(r) {
  const ref = r.referer ? r.referer : "无来源";
  return "<div class='hit'><b>" + esc(when(r.ts)) + "</b> · " + esc(r.method) + " " + esc(r.path || "/") +
    "<br><span class='muted'>来源</span> " + esc(ref) +
    "<br><span class='muted'>设备</span> " + esc(r.device) + " · " + esc(r.browser) + " " + esc(r.browser_ver) + " · " + esc(r.os) +
    "<br><span class='muted'>语言</span> " + esc(r.lang) + " · " + esc(r.accept_lang) +
    " · <span class='muted'>状态</span> " + esc(r.status) +
    (r.org ? "<br><span class='muted'>组织</span> AS" + esc(r.asn) + " " + esc(r.org) : "");
}
async function loadKids(box, row) {
  const p = new URLSearchParams();
  p.set("flat", "1");
  p.set("ip", row.ip);
  p.set("from", String(row.ts0));
  p.set("to", String(row.ts1));
  p.set("size", "100");
  p.set("sort", $("sort").value);
  const data = await api("/admin/api/logs?" + p.toString());
  box.innerHTML = (data.rows || []).map(hitLine).join("") || "<p class='muted'>没有明细</p>";
}
function paintRows(data) {
  const rows = data.rows || [];
  const tb = $("rows");
  const mobi = $("mobi");
  tb.innerHTML = "";
  mobi.innerHTML = "";
  rows.forEach((r, i) => {
    const tr = document.createElement("tr");
    tr.className = "group";
    const where = r.usage || [r.country, r.region, r.city].filter(Boolean).join(" ");
    const org = (r.asn ? "AS" + r.asn + " " : "") + (r.org || "");
    const n = r.n || 1;
    const ts = $("sort").value === "first" ? (r.ts0 || r.ts) : (r.ts1 || r.ts);
    tr.innerHTML = "<td>" + esc(when(ts)) + "</td><td>" + esc(r.ip) + "</td><td>" + esc(where) + "<br><span class='muted'>" + esc(org) + "</span></td><td>" + esc((r.paths && r.paths[0]) || r.path || "/") + "</td><td>" + esc(r.device) + " · " + esc(r.browser) + "</td><td>" + n + "</td>";
    tb.appendChild(tr);
    const kids = document.createElement("tr");
    kids.className = "kids";
    kids.hidden = true;
    kids.innerHTML = "<td colspan='6'><div class='kidsbox'>加载中…</div></td>";
    tb.appendChild(kids);
    const card = document.createElement("article");
    card.className = "panel";
    card.innerHTML = "<b>" + esc(r.ip) + "</b> · " + n + " 次<br><span class='muted'>" + esc(when(r.ts0 || r.ts)) + " → " + esc(when(r.ts1 || r.ts)) + "</span><br>" + esc(where) + " " + esc(org) + "<div class='kidsbox'></div>";
    mobi.appendChild(card);
    const open = async () => {
      const box = kids.querySelector(".kidsbox");
      const box2 = card.querySelector(".kidsbox");
      kids.hidden = !kids.hidden;
      if (!kids.hidden && !kids.dataset.loaded) {
        try {
          await loadKids(box, r);
          box2.innerHTML = box.innerHTML;
          kids.dataset.loaded = "1";
        } catch (e) { box.textContent = e.message; }
      }
    };
    tr.addEventListener("click", open);
    card.addEventListener("click", open);
  });
  const pages = Math.max(1, Math.ceil((data.total || 0) / (data.size || 40)));
  $("page").textContent = page + " / " + pages;
  $("sum").textContent = "分组 " + (data.total || 0) + " · 请求 " + (data.hits || 0);
  $("prev").disabled = page <= 1;
  $("next").disabled = page >= pages;
}
async function loadLogs() {
  try {
    $("err").textContent = "";
    const data = await api("/admin/api/logs?" + logParams(false).toString());
    paintRows(data);
  } catch (e) { $("err").textContent = e.message; }
}
if (PAGE === "dash") {
  $("range").addEventListener("change", loadDash);
  loadDash();
  setInterval(loadDash, 30000);
}
if (PAGE === "logs") {
  $("query").addEventListener("click", () => { page = 1; loadLogs(); });
  ["gap","sort"].forEach(id => $(id).addEventListener("change", () => { page = 1; loadLogs(); }));
  $("prev").addEventListener("click", () => { if (page > 1) { page--; loadLogs(); } });
  $("next").addEventListener("click", () => { page++; loadLogs(); });
  $("export").addEventListener("click", () => { location.href = "/admin/export.csv?" + logParams(true).toString(); });
  loadLogs();
}
async function postForm(form, errId) {
  const fd = new FormData(form);
  const body = new URLSearchParams();
  fd.forEach((v, k) => { if (v) body.append(k, v); });
  if (!body.has("log_enabled") && form.id === "settings") body.set("log_enabled", "0");
  try {
    await api(form.id === "password" ? "/admin/api/password" : "/admin/api/settings", { method: "POST", headers: { "Content-Type": "application/x-www-form-urlencoded" }, body });
    $(errId).textContent = "已保存";
    if (form.id === "password") form.reset();
  } catch (e) { $(errId).textContent = e.message; }
}
if (PAGE === "settings") {
  $("settings").addEventListener("submit", (ev) => { ev.preventDefault(); postForm(ev.target, "seterr"); });
  $("password").addEventListener("submit", (ev) => { ev.preventDefault(); postForm(ev.target, "pwerr"); });
}
`
