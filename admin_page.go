package main

import (
	"html"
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
<style>
  :root { color-scheme: dark; }
  body { margin:0; min-height:100vh; display:flex; align-items:center; justify-content:center; background:#0c0f13; color:#e6ebf2; font:15px/1.5 system-ui,"PingFang SC","Microsoft YaHei",sans-serif; }
  form { width:min(380px, calc(100% - 36px)); background:#161c26; border:1px solid #2c3848; border-radius:18px; padding:28px 24px; }
  h1 { margin:0 0 6px; font-size:20px; }
  p.sub { margin:0 0 18px; color:#8b97a6; font-size:13px; }
  label { display:block; margin:12px 0 6px; color:#8b97a6; font-size:12px; }
  input { width:100%; box-sizing:border-box; background:#0c0f13; color:#e6ebf2; border:1px solid #2c3848; border-radius:10px; padding:11px 12px; font:inherit; }
  button { margin-top:18px; width:100%; border:0; border-radius:10px; padding:11px; background:#e4b25c; color:#1a1408; font:inherit; font-weight:650; cursor:pointer; }
  .err { color:#ff8d7a; margin:0 0 8px; }
</style>
</head>
<body>
<form method="post" action="/admin/login" autocomplete="on">
  <h1>管理登录</h1>
  <p class="sub">访问日志仅在此查看，前台页面没有入口。</p>
  ` + err + `
  <label>账号</label>
  <input name="username" autocomplete="username" required>
  <label>密码</label>
  <input name="password" type="password" autocomplete="current-password" required>
  <button type="submit">进入</button>
</form>
</body>
</html>`
}

func adminHTML(page, csrf string) []byte {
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
  <div>
    <h1>`)
	b.WriteString(html.EscapeString(pageTitle(page)))
	b.WriteString(`</h1>
    <div class="sub" id="meta"></div>
  </div>
  <nav>
    <a class="`)
	b.WriteString(navOn(page, "screen"))
	b.WriteString(`" href="/admin/">大屏</a>
    <a class="`)
	b.WriteString(navOn(page, "logs"))
	b.WriteString(`" href="/admin/logs">日志</a>
    <a class="`)
	b.WriteString(navOn(page, "settings"))
	b.WriteString(`" href="/admin/settings">配置</a>
  </nav>
  <div class="row">
    <button type="button" id="auto" class="on">实时</button>
    <button type="button" id="reload">刷新</button>
    <button type="button" id="logout">退出</button>
  </div>
</header>
<main>`)
	switch page {
	case "logs":
		b.WriteString(logsBody())
	case "settings":
		b.WriteString(settingsBody())
	default:
		b.WriteString(screenBody())
	}
	b.WriteString(`</main>
<div id="drawer" class="drawer hide"></div>
<script>
var CSRF = `)
	b.Write(mustJSON(csrf))
	b.WriteString(`;
var PAGE = `)
	b.Write(mustJSON(page))
	b.WriteString(`;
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

func navOn(page, name string) string {
	if page == name {
		return "on"
	}
	return ""
}

func screenBody() string {
	return `<section class="filters">
    <div class="row">
      <button type="button" data-range="1h">1 小时</button>
      <button type="button" data-range="24h" class="on">24 小时</button>
      <button type="button" data-range="7d">7 天</button>
      <button type="button" data-range="30d">30 天</button>
      <button type="button" class="primary" id="query">刷新</button>
    </div>
    <div class="errline" id="err"></div>
  </section>
  <section class="kpis" id="kpis"></section>
  <section class="grid2">
    <div class="panel"><h2>请求趋势</h2><div class="bars" id="hourly"></div></div>
    <div class="panel"><h2>国家 / 地区</h2><div class="list" id="countries"></div></div>
  </section>
  <section class="grid3">
    <div class="panel"><h2>设备</h2><div class="list" id="devices"></div></div>
    <div class="panel"><h2>浏览器</h2><div class="list" id="browsers"></div></div>
    <div class="panel"><h2>语言</h2><div class="list" id="langs"></div></div>
  </section>
  <section class="grid2">
    <div class="panel"><h2>ASN / 组织</h2><div class="list" id="orgs"></div></div>
    <div class="panel"><h2>路径</h2><div class="list" id="paths"></div></div>
  </section>
  <section class="panel"><h2>来源</h2><div class="list" id="refs"></div></section>`
}

func logsBody() string {
	return `<section class="filters">
    <div class="row">
      <button type="button" data-range="1h">1 小时</button>
      <button type="button" data-range="24h" class="on">24 小时</button>
      <button type="button" data-range="7d">7 天</button>
      <button type="button" data-range="30d">30 天</button>
      <input id="from" type="datetime-local" aria-label="开始">
      <input id="to" type="datetime-local" aria-label="结束">
      <input id="ip" placeholder="IP">
      <input id="country" placeholder="国家码" size="6">
      <input id="path" placeholder="路径" size="10">
      <select id="device"><option value="">设备</option><option>desktop</option><option>mobile</option><option>tablet</option><option>bot</option><option>unknown</option></select>
      <select id="browser"><option value="">浏览器</option><option>Chrome</option><option>Safari</option><option>Firefox</option><option>Edge</option><option>WeChat</option><option>unknown</option></select>
      <select id="lang"><option value="">语言</option><option value="en">en</option><option value="zh-Hans">zh-Hans</option><option value="zh-Hant">zh-Hant</option></select>
      <select id="bot"><option value="">全部</option><option value="0">非机器人</option><option value="1">仅机器人</option></select>
      <input id="q" placeholder="搜索 IP / ASN / 组织 / 城市 / 来源">
      <select id="gap" title="同一 IP 间隔不超过此时长就收成一组">
        <option value="1">间隔 1 分钟</option>
        <option value="10" selected>间隔 10 分钟</option>
        <option value="30">间隔 30 分钟</option>
      </select>
      <select id="sort" title="列表排序">
        <option value="latest" selected>最新访问优先</option>
        <option value="first">首次访问优先</option>
      </select>
      <button type="button" id="fold" class="on">折叠</button>
      <button type="button" class="primary" id="query">筛选</button>
      <button type="button" id="export">导出 CSV</button>
    </div>
    <div class="errline" id="err"></div>
    <div class="hint" id="foldhint">同一 IP 在间隔内的连续访问收成一组。点一行展开每一次，再点单条看详情。</div>
  </section>
  <section class="panel">
    <div class="tablewrap">
      <table>
        <thead><tr>
          <th>时间</th><th>IP</th><th>位置</th><th>ASN</th><th>组织</th><th>路径</th><th>状态</th><th>设备</th><th>浏览器</th><th>来源</th><th>耗时</th>
        </tr></thead>
        <tbody id="rows"></tbody>
      </table>
    </div>
    <div class="cards" id="cards"></div>
    <div class="pager"><span id="count"></span><span class="row"><button type="button" id="prev">上一页</button><span id="pageno"></span><button type="button" id="next">下一页</button></span></div>
  </section>`
}

func settingsBody() string {
	return `<section class="panel">
    <h2>日志</h2>
    <div class="form">
      <label>保留天数<input id="retention" type="number" min="1" max="730"></label>
      <label>登录有效小时<input id="hours" type="number" min="1" max="168"></label>
      <label><span><input id="logon" type="checkbox"> 记录访问</span></label>
      <div><button type="button" class="primary" id="save">保存</button></div>
    </div>
    <p class="errline" id="err"></p>
  </section>
  <section class="panel">
    <h2>账号</h2>
    <p class="sub">当前账号 <b id="curuser"></b>。修改后需要重新登录。</p>
    <div class="form">
      <label>新账号，留空则不改<input id="user" autocomplete="username"></label>
      <label>当前密码<input id="cur" type="password" autocomplete="current-password"></label>
      <label>新密码，至少 8 位，留空则不改<input id="npw" type="password" autocomplete="new-password"></label>
      <div><button type="button" id="savepw">修改账号或密码</button></div>
    </div>
  </section>`
}

const adminCSS = `
  :root { color-scheme: dark; }
  * { box-sizing: border-box; }
  body { margin:0; background:#0b0e13; color:#e6ebf2; font:14px/1.45 system-ui,"PingFang SC","Microsoft YaHei",sans-serif; }
  header { display:flex; flex-wrap:wrap; gap:10px 16px; align-items:center; justify-content:space-between; padding:12px 16px; border-bottom:1px solid #243041; background:#0b0e13; }
  h1 { margin:0; font-size:18px; }
  nav { display:flex; gap:6px; flex-wrap:wrap; }
  nav a { color:#c5d0dc; text-decoration:none; padding:7px 12px; border-radius:9px; border:1px solid #314156; }
  nav a.on { background:#e4b25c; color:#1a1408; border-color:#e4b25c; font-weight:650; }
  .sub { color:#8b97a6; font-size:12px; }
  button { background:#1c2633; color:#e6ebf2; border:1px solid #314156; border-radius:9px; padding:7px 12px; font:inherit; cursor:pointer; }
  button.primary { background:#e4b25c; color:#1a1408; border-color:#e4b25c; font-weight:650; }
  button.on { border-color:#e4b25c; color:#e4b25c; }
  .row { display:flex; flex-wrap:wrap; gap:8px; align-items:center; }
  main { padding:14px 16px 40px; display:grid; gap:14px; max-width:1440px; margin:0 auto; }
  .filters, .panel, .kpis { background:#141a23; border:1px solid #243041; border-radius:14px; }
  .filters { padding:12px; }
  input, select { background:#0c0f13; color:#e6ebf2; border:1px solid #314156; border-radius:8px; padding:7px 9px; font:inherit; max-width:100%; }
  .kpis { display:grid; grid-template-columns:repeat(6, minmax(0,1fr)); }
  .kpi { padding:12px; min-width:0; }
  .kpi b { display:block; font-size:22px; font-weight:650; }
  .kpi span { color:#8b97a6; font-size:12px; }
  .grid2 { display:grid; grid-template-columns:minmax(0,1.4fr) minmax(0,.8fr); gap:14px; }
  .grid3 { display:grid; grid-template-columns:repeat(3, minmax(0,1fr)); gap:14px; }
  .panel { padding:12px 14px; min-width:0; }
  .panel h2 { margin:0 0 10px; font-size:13px; color:#8b97a6; font-weight:600; }
  .bars { display:flex; align-items:flex-end; gap:3px; height:110px; }
  .bars i { flex:1; background:linear-gradient(#e4b25c,#8a6a32); border-radius:3px 3px 0 0; min-height:2px; display:block; }
  .list { display:grid; gap:7px; }
  .list .item { display:grid; grid-template-columns:minmax(0,1fr) auto; gap:8px; align-items:center; font-size:12px; }
  .list em { font-style:normal; display:block; height:7px; background:#243041; border-radius:99px; overflow:hidden; }
  .list em b { display:block; height:100%; background:#76baff; }
  .name { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
  .tablewrap { max-height:min(72vh, 860px); overflow:auto; border:1px solid #243041; border-radius:12px; }
  table { width:max-content; min-width:100%; border-collapse:separate; border-spacing:0; font-size:13px; }
  th, td { text-align:left; padding:10px 12px; border-bottom:1px solid #243041; vertical-align:top; }
  th { color:#9aa8b8; font-weight:650; position:sticky; top:0; z-index:2; background:#1c2633; box-shadow:inset 0 -1px 0 #314156; white-space:nowrap; }
  td { white-space:nowrap; }
  td.place, td.org, td.ref { white-space:normal; overflow-wrap:anywhere; }
  td.place { min-width:140px; max-width:240px; }
  td.asn { min-width:96px; color:#ffd89a; font-weight:650; }
  td.org { min-width:160px; max-width:280px; }
  td.ref { min-width:120px; max-width:220px; color:#9aa8b8; }
  tr { cursor:pointer; }
  tr:hover td { background:#1b2430; }
  .cards { display:none; gap:10px; }
  .card { background:#10161e; border:1px solid #243041; border-radius:12px; padding:10px 12px; cursor:pointer; }
  .cardtop { display:flex; justify-content:space-between; gap:8px; align-items:baseline; margin-bottom:6px; }
  .cardtop b { overflow-wrap:anywhere; }
  .cardtop span { color:#8b97a6; font-size:12px; white-space:nowrap; }
  .pair { display:grid; grid-template-columns:64px minmax(0,1fr); gap:8px; padding:3px 0; }
  .pair span { color:#8b97a6; }
  .pair b { font-weight:550; overflow-wrap:anywhere; }
  .pair b.asn { color:#ffd89a; }
  .pager { display:flex; flex-wrap:wrap; justify-content:space-between; gap:8px; align-items:center; margin-top:10px; color:#8b97a6; }
  .drawer { position:fixed; inset:0 0 0 auto; width:min(480px,100%); background:#121820; border-left:1px solid #314156; z-index:9; overflow:auto; padding:16px 16px 32px; }
  .kv { display:grid; grid-template-columns:minmax(72px,108px) minmax(0,1fr); gap:6px 10px; padding:7px 0; border-bottom:1px solid #243041; }
  .kv .k { color:#8b97a6; }
  .kv .v { overflow-wrap:anywhere; }
  .hide { display:none; }
  .errline { color:#ff8d7a; min-height:1.2em; }
  .form { display:grid; gap:12px; max-width:560px; }
  .form label { display:grid; gap:6px; color:#8b97a6; font-size:13px; }
  td.when { white-space:normal; min-width:156px; line-height:1.35; }
  td.when .sub { display:block; }
  .pill { display:inline-block; margin-left:8px; padding:0 7px; border-radius:99px; background:#3d3118; color:#ffd89a; font-size:12px; font-weight:650; vertical-align:1px; }
  .caret { display:inline-block; width:14px; color:#e4b25c; }
  tr.child td { background:#0e141c; padding:0; cursor:default; }
  tr.child:hover td { background:#0e141c; }
  .hit { padding:8px 12px 10px; border-bottom:1px solid #243041; cursor:pointer; }
  .hit:hover { background:#1b2430; }
  .hit-top { display:flex; flex-wrap:wrap; gap:4px 12px; align-items:baseline; margin-bottom:2px; }
  .hit-top .req { overflow-wrap:anywhere; font-weight:650; }
  .hit .pair { padding:2px 0; }
  .hit .muted { color:#8b97a6; }
  .hint { color:#8b97a6; font-size:12px; margin:6px 2px 0; }
  .kids { display:grid; }
  @media (max-width: 1100px) {
    .kpis { grid-template-columns:repeat(3, minmax(0,1fr)); }
    .grid2, .grid3 { grid-template-columns:1fr; }
  }
  @media (max-width: 860px) {
    .tablewrap { display:none; }
    .cards { display:grid; }
    .kpis { grid-template-columns:repeat(2, minmax(0,1fr)); }
    main { padding:12px; }
  }
`

const adminJS = `
var range = "24h";
var page = 1;
var pages = 1;
var size = 40;
var rows = [];
var auto = true;
var grouped = true;
function $(id) { return document.getElementById(id); }
function el(tag, cls, text) {
  var n = document.createElement(tag);
  if (cls) n.className = cls;
  if (text != null) n.textContent = text;
  return n;
}
function pad(n) { return (n < 10 ? "0" : "") + n; }
function fmt(ts) {
  var d = new Date(ts);
  return d.getFullYear() + "-" + pad(d.getMonth()+1) + "-" + pad(d.getDate()) + " " + pad(d.getHours()) + ":" + pad(d.getMinutes()) + ":" + pad(d.getSeconds());
}
function kb(n) {
  if (n < 1024) return n + " B";
  if (n < 1048576) return (n/1024).toFixed(1) + " KB";
  return (n/1048576).toFixed(2) + " MB";
}
function dash(v) { return v == null || v === "" ? "—" : String(v); }
function asnText(r) { return r.asn ? "AS" + r.asn : "—"; }
function fromMs() {
  if (range === "1h") return Date.now() - 3600000;
  if (range === "7d") return Date.now() - 7 * 86400000;
  if (range === "30d") return Date.now() - 30 * 86400000;
  if (range === "custom") {
    var f = $("from");
    if (f && f.value) return new Date(f.value).getTime();
  }
  return Date.now() - 86400000;
}
function toMs() {
  if (range !== "custom") return 0;
  var t = $("to");
  if (t && t.value) return new Date(t.value).getTime();
  return 0;
}
function filters() {
  var p = new URLSearchParams();
  p.set("from", String(fromMs()));
  var to = toMs();
  if (to) p.set("to", String(to));
  ["ip","country","path","device","browser","lang","bot","q"].forEach(function(id) {
    var n = $(id);
    if (n && n.value) p.set(id, n.value.trim());
  });
  if (PAGE === "logs") {
    if (!grouped) p.set("flat", "1");
    else if ($("gap")) p.set("gap", $("gap").value || "10");
    if ($("sort")) p.set("sort", $("sort").value || "latest");
  }
  p.set("page", String(page));
  p.set("size", String(size));
  return p;
}
function api(url, method, body) {
  var opt = { method: method || "GET", headers: { "X-CSRF": CSRF } };
  if (body != null) {
    opt.headers["Content-Type"] = "application/json";
    opt.body = JSON.stringify(body);
  }
  return fetch(url, opt).then(function(res) {
    if (res.status === 401) { location.href = "/admin/"; return null; }
    return res.json().catch(function(){ return {}; }).then(function(data) {
      if (!res.ok) throw new Error((data && data.error) || "请求失败");
      return data;
    });
  });
}
function showErr(e) {
  var n = $("err");
  if (n) n.textContent = e && e.message ? e.message : "";
}
function bars(list, host) {
  if (!host) return;
  host.textContent = "";
  var max = 1;
  (list || []).forEach(function(x){ if (x.n > max) max = x.n; });
  (list || []).forEach(function(x) {
    var row = el("div", "item");
    row.appendChild(el("span", "name", (x.label ? x.label + " " : "") + x.k));
    row.appendChild(el("span", "", String(x.n)));
    var track = el("em");
    var fill = el("b");
    fill.style.width = Math.max(2, Math.round(x.n / max * 100)) + "%";
    track.appendChild(fill);
    host.appendChild(row);
    host.appendChild(track);
  });
  if (!list || !list.length) host.appendChild(el("div", "", "暂无"));
}
function loadStats() {
  var p = filters();
  p.delete("page");
  p.delete("size");
  return api("/admin/api/stats?" + p.toString()).then(function(st) {
    if (!st) return;
    var box = $("kpis");
    if (box) {
      box.textContent = "";
      [[st.total, "请求"], [st.unique_ip, "独立 IP"], [st.pages, "页面"], [st.images, "图片"], [st.bots, "机器人"], [st.avg_ms + " ms", "平均耗时"]].forEach(function(it) {
        var d = el("div", "kpi");
        d.appendChild(el("b", "", String(it[0])));
        d.appendChild(el("span", "", it[1]));
        box.appendChild(d);
      });
    }
    var hb = $("hourly");
    if (hb) {
      hb.textContent = "";
      var max = 1;
      (st.hourly || []).forEach(function(x){ if (x.n > max) max = x.n; });
      (st.hourly || []).forEach(function(x) {
        var i = document.createElement("i");
        i.style.height = Math.max(2, Math.round(x.n / max * 100)) + "%";
        i.title = fmt(x.t) + "  " + x.n;
        hb.appendChild(i);
      });
    }
    bars(st.countries, $("countries"));
    bars(st.devices, $("devices"));
    bars(st.browsers, $("browsers"));
    bars(st.langs, $("langs"));
    bars(st.paths, $("paths"));
    bars(st.orgs, $("orgs"));
    bars(st.referers, $("refs"));
    var extra = st.dropped ? " · 丢弃 " + st.dropped : "";
    if ($("meta")) $("meta").textContent = "库 " + kb(st.db_bytes || 0) + " · 保留 " + st.retention_days + " 天" + extra + (st.log_enabled ? "" : " · 记录已暂停");
    showErr(null);
  }).catch(showErr);
}
function addCell(tr, text, cls) {
  var td = el("td", cls, text);
  tr.appendChild(td);
  return td;
}
function whenText(r) {
  if (!grouped || !r.n || r.n < 2) return [fmt(r.ts)];
  var a = fmt(r.ts0), b = fmt(r.ts1 || r.ts);
  if (a.slice(0, 10) === b.slice(0, 10)) b = b.slice(11);
  return [a, "至 " + b];
}
function pathText(r) {
  var list = r.paths && r.paths.length ? r.paths : (r.path ? [r.path] : []);
  if (!list.length) return "—";
  var s = list.slice(0, 4).join("  ");
  if (list.length > 4) s += "  +" + (list.length - 4);
  return s;
}
function paintKids(box, list) {
  box.textContent = "";
  (list || []).forEach(function(hit) {
    var line = el("div", "hit");
    var top = el("div", "hit-top");
    top.appendChild(el("b", "", fmt(hit.ts)));
    var req = (hit.method ? hit.method + " " : "") + (hit.path || "/");
    if (hit.query) req += hit.query.charAt(0) === "?" ? hit.query : "?" + hit.query;
    top.appendChild(el("span", "req", req));
    top.appendChild(el("span", "muted", String(hit.status) + " · " + (hit.dur_ms || 0) + " ms"));
    line.appendChild(top);
    var pairs = [
      ["来源", hit.referer || "—"],
      ["设备", [hit.device, (hit.browser || "") + (hit.browser_ver ? " " + hit.browser_ver : ""), (hit.os || "") + (hit.os_ver ? " " + hit.os_ver : "")].filter(Boolean).join(" · ")],
      ["语言", hit.lang || "—"],
      ["位置", [hit.usage_zh || hit.city || hit.country, hit.asn ? "AS" + hit.asn : "", hit.org].filter(Boolean).join(" · ") || "—"]
    ];
    if (hit.origin) pairs.splice(1, 0, ["入口", hit.origin]);
    if (hit.host) pairs.push(["主机", hit.host]);
    if (hit.cache) pairs.push(["缓存", hit.cache]);
    var fetchBits = [hit.sec_dest, hit.sec_mode, hit.sec_site].filter(Boolean).join(" · ");
    if (fetchBits) pairs.push(["拉取", fetchBits]);
    pairs.forEach(function(it) {
      var pair = el("div", "pair");
      pair.appendChild(el("span", "", it[0]));
      pair.appendChild(el("b", "", dash(it[1])));
      line.appendChild(pair);
    });
    line.addEventListener("click", function(ev) {
      ev.stopPropagation();
      openDetail(hit);
    });
    box.appendChild(line);
  });
  if (!list || !list.length) box.appendChild(el("div", "hit", "这一组没有明细"));
}
function loadKids(r) {
  var p = filters();
  p.set("flat", "1");
  p.set("ip", r.ip);
  p.set("from", String(r.ts0));
  p.set("to", String((r.ts1 || r.ts) + 1));
  p.delete("gap");
  p.set("page", "1");
  p.set("size", "200");
  return api("/admin/api/logs?" + p.toString());
}
function bindGroup(node, caret, box, r) {
  node.addEventListener("click", function(ev) {
    if (ev.target.closest && ev.target.closest(".hit")) return;
    if (!(grouped && r.n > 1)) { openDetail(r); return; }
    var open = box.className.indexOf("hide") >= 0;
    box.className = open ? (box.tagName === "TR" ? "" : "kids") : "hide";
    if (box.tagName === "TR") box.className = open ? "child" : "child hide";
    if (caret) caret.textContent = open ? "▾" : "▸";
    if (open && !box.dataset.loaded) {
      box.dataset.loaded = "1";
      var host = box.tagName === "TR" ? box.firstChild : box;
      host.textContent = "加载中…";
      loadKids(r).then(function(data) {
        if (!data) return;
        if (box.tagName === "TR") {
          host.textContent = "";
          var inner = el("div", "kids");
          paintKids(inner, data.rows || []);
          host.appendChild(inner);
        } else {
          paintKids(host, data.rows || []);
        }
      }).catch(function(e) {
        box.dataset.loaded = "";
        showErr(e);
      });
    }
  });
}
function loadLogs() {
  return api("/admin/api/logs?" + filters().toString()).then(function(data) {
    if (!data) return;
    rows = data.rows || [];
    pages = Math.max(1, Math.ceil((data.total || 0) / size));
    if ($("count")) {
      $("count").textContent = data.grouped ? ("共 " + (data.total || 0) + " 组 · " + (data.hits || 0) + " 次") : ("共 " + (data.total || 0) + " 条");
    }
    if ($("pageno")) $("pageno").textContent = page + " / " + pages;
    if ($("foldhint")) $("foldhint").className = grouped ? "hint" : "hint hide";
    var tb = $("rows");
    if (tb) tb.textContent = "";
    var cards = $("cards");
    if (cards) cards.textContent = "";
    rows.forEach(function(r) {
      var multi = grouped && r.n > 1;
      if (tb) {
        var tr = document.createElement("tr");
        var when = addCell(tr, "", "when");
        whenText(r).forEach(function(line, i) {
          if (i) when.appendChild(el("span", "sub", line));
          else when.appendChild(document.createTextNode(line));
        });
        var ip = addCell(tr, "", "");
        var caret = null;
        if (multi) {
          caret = el("span", "caret", "▸");
          ip.appendChild(caret);
        }
        ip.appendChild(document.createTextNode(dash(r.ip)));
        if (multi) ip.appendChild(el("span", "pill", "×" + r.n));
        addCell(tr, dash(r.usage_zh || r.city || r.country), "place");
        addCell(tr, asnText(r), "asn");
        addCell(tr, dash(r.org), "org");
        addCell(tr, pathText(r), "place");
        addCell(tr, String(r.status), "");
        addCell(tr, dash(r.device), "");
        addCell(tr, dash((r.browser || "") + (r.browser_ver ? " " + r.browser_ver : "")), "");
        addCell(tr, dash(r.referer), "ref");
        addCell(tr, multi ? "—" : ((r.dur_ms || 0) + " ms"), "");
        var sub = document.createElement("tr");
        sub.className = "child hide";
        var subtd = document.createElement("td");
        subtd.colSpan = 11;
        sub.appendChild(subtd);
        bindGroup(tr, caret, sub, r);
        tb.appendChild(tr);
        tb.appendChild(sub);
      }
      if (cards) {
        var card = el("article", "card");
        var top = el("div", "cardtop");
        top.appendChild(el("b", "", dash(r.ip)));
        if (multi) top.appendChild(el("span", "pill", "×" + r.n));
        top.appendChild(el("span", "", whenText(r).join(" ")));
        card.appendChild(top);
        [["位置", r.usage_zh || r.city || r.country, ""], ["ASN", asnText(r), "asn"], ["组织", r.org, ""], ["路径", pathText(r), ""], ["设备", (r.device || "") + " · " + (r.browser || ""), ""], ["来源", r.referer, ""]].forEach(function(it) {
          var pair = el("div", "pair");
          pair.appendChild(el("span", "", it[0]));
          pair.appendChild(el("b", it[2], dash(it[1])));
          card.appendChild(pair);
        });
        var kids = el("div", "kids hide");
        card.appendChild(kids);
        bindGroup(card, multi ? { textContent: "" } : null, kids, r);
        cards.appendChild(card);
      }
    });
    showErr(null);
  }).catch(showErr);
}
function loadConfig() {
  return api("/admin/api/stats").then(function(st) {
    if (!st) return;
    if ($("retention")) $("retention").value = st.retention_days;
    if ($("hours")) $("hours").value = st.session_hours;
    if ($("logon")) $("logon").checked = !!st.log_enabled;
    if ($("curuser")) $("curuser").textContent = st.username || "";
    if ($("meta")) $("meta").textContent = "库 " + kb(st.db_bytes || 0);
    showErr(null);
  }).catch(showErr);
}
function addKV(box, k, v) {
  if (v == null || v === "" || v === false) return;
  var row = el("div", "kv");
  row.appendChild(el("span", "k", k));
  row.appendChild(el("span", "v", String(v)));
  box.appendChild(row);
}
function openDetail(r) {
  var box = $("drawer");
  if (!box) return;
  box.className = "drawer";
  box.textContent = "";
  var top = el("div", "row");
  var close = el("button", "", "关闭");
  close.addEventListener("click", function(){ box.className = "drawer hide"; box.textContent = ""; });
  top.appendChild(el("b", "", r.ip || "详情"));
  top.appendChild(close);
  box.appendChild(top);
  var coord = "";
  if (r.lat || r.lon) {
    coord = Number(r.lat).toFixed(6) + ", " + Number(r.lon).toFixed(6);
    if (r.accuracy_km) coord += "   ±" + r.accuracy_km + " km";
  }
  addKV(box, "时间", fmt(r.ts));
  addKV(box, "UTC", new Date(r.ts).toISOString());
  addKV(box, "连接 IP", r.ip);
  addKV(box, "协议族", r.version ? "IPv" + r.version : "");
  addKV(box, "位置", r.usage_zh);
  addKV(box, "ASN", r.asn ? "AS" + r.asn : "");
  addKV(box, "组织", r.org);
  addKV(box, "国家", (r.country || "") + " " + (r.country_code || ""));
  addKV(box, "地区", r.region);
  addKV(box, "城市", r.city);
  addKV(box, "注册地", (r.registered_zh || r.registered || "") + " " + (r.registered_code || ""));
  addKV(box, "纬度, 经度", coord);
  addKV(box, "时区", r.timezone);
  addKV(box, "路径", r.path);
  addKV(box, "状态", r.status);
  addKV(box, "耗时", r.dur_ms + " ms");
  addKV(box, "设备", r.device);
  addKV(box, "浏览器", (r.browser || "") + " " + (r.browser_ver || ""));
  addKV(box, "系统", (r.os || "") + " " + (r.os_ver || ""));
  addKV(box, "语言", r.lang);
  addKV(box, "来源", r.referer);
  addKV(box, "User-Agent", r.ua);
  addKV(box, "边缘 IP", r.edge_ip);
  addKV(box, "CF 机房", r.cf_colo);
  addKV(box, "CF 国家", r.cf_country);
  var extra = r.extra || {};
  if (typeof extra === "string") {
    try { extra = JSON.parse(extra); } catch (e) { extra = extra ? {"附加": extra} : {}; }
  }
  Object.keys(extra).forEach(function(k){ addKV(box, k, extra[k]); });
}
document.querySelectorAll("[data-range]").forEach(function(btn) {
  btn.addEventListener("click", function() {
    range = btn.getAttribute("data-range");
    document.querySelectorAll("[data-range]").forEach(function(b){ b.className = ""; });
    btn.className = "on";
    page = 1;
    if (PAGE === "logs") loadLogs(); else loadStats();
  });
});
["from","to"].forEach(function(id) {
  var n = $(id);
  if (!n) return;
  n.addEventListener("change", function() {
    range = "custom";
    document.querySelectorAll("[data-range]").forEach(function(b){ b.className = ""; });
    page = 1;
    if (PAGE === "logs") loadLogs();
  });
});
if ($("query")) $("query").addEventListener("click", function(){ page = 1; if (PAGE === "logs") loadLogs(); else loadStats(); });
if ($("fold")) $("fold").addEventListener("click", function() {
  grouped = !grouped;
  $("fold").className = grouped ? "on" : "";
  page = 1;
  loadLogs();
});
if ($("gap")) $("gap").addEventListener("change", function() {
  if (!grouped) return;
  page = 1;
  loadLogs();
});
if ($("sort")) $("sort").addEventListener("change", function() {
  page = 1;
  loadLogs();
});
if ($("reload")) $("reload").addEventListener("click", function(){ if (PAGE === "logs") loadLogs(); else if (PAGE === "settings") loadConfig(); else loadStats(); });
if ($("export")) $("export").addEventListener("click", function(){ location.href = "/admin/export.csv?" + filters().toString(); });
if ($("prev")) $("prev").addEventListener("click", function(){ if (page > 1) { page--; loadLogs(); } });
if ($("next")) $("next").addEventListener("click", function(){ if (page < pages) { page++; loadLogs(); } });
if ($("auto")) {
  if (PAGE !== "screen") $("auto").className = "hide";
  $("auto").addEventListener("click", function(){ auto = !auto; $("auto").className = auto ? "on" : ""; });
}
if ($("logout")) $("logout").addEventListener("click", function(){ api("/admin/logout", "POST", {}).then(function(){ location.href = "/admin/"; }).catch(showErr); });
if ($("save")) $("save").addEventListener("click", function() {
  api("/admin/api/settings", "POST", {
    retention_days: Number($("retention").value),
    session_hours: Number($("hours").value),
    log_enabled: $("logon").checked
  }).then(function(){ showErr(null); loadConfig(); }).catch(showErr);
});
if ($("savepw")) $("savepw").addEventListener("click", function() {
  api("/admin/api/password", "POST", {
    current: $("cur").value,
    username: $("user").value.trim(),
    password: $("npw").value
  }).then(function(data){
    if (data && data.relogin) location.href = "/admin/";
  }).catch(showErr);
});
if (PAGE === "screen") {
  loadStats();
  setInterval(function(){ if (auto) loadStats(); }, 20000);
} else if (PAGE === "logs") {
  loadLogs();
} else {
  loadConfig();
}
`
