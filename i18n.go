package main

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
)

type lang string

const (
	langEN   lang = "en"
	langHans lang = "zh-Hans"
	langHant lang = "zh-Hant"
)

var dict = map[lang]map[string]string{
	langEN: {
		"title":      "IP Info",
		"pageTitle":  "IP Info",
		"usage":      "Location",
		"registered": "Registered",
		"org":        "Organization",
		"coords":     "Coordinates",
		"missing":    "Not detected",
		"unknown":    "Unknown",
		"private":    "Private or reserved",
		"noreg":      "No public registry",
		"footer":     "Source  GeoLite2 · MaxMind",
		"probing":    "Detecting IPv4 / IPv6…",
		"v4no":       "IPv4 unreachable",
		"v6no":       "IPv6 unreachable",
		"imgapi":     "Image",
		"jsonapi":    "JSON",
	},
	langHans: {
		"title":      "IP 信息",
		"pageTitle":  "IP 信息",
		"usage":      "使用地",
		"registered": "注册地",
		"org":        "组织",
		"coords":     "位置",
		"missing":    "未检测到",
		"unknown":    "未知",
		"private":    "私网或保留地址",
		"noreg":      "无公开注册信息",
		"footer":     "数据来源  GeoLite2 · MaxMind",
		"probing":    "正在探测 IPv4 / IPv6…",
		"v4no":       "IPv4 不可达",
		"v6no":       "IPv6 不可达",
		"imgapi":     "图片接口",
		"jsonapi":    "数据接口",
	},
	langHant: {
		"title":      "IP 資訊",
		"pageTitle":  "IP 資訊",
		"usage":      "使用地",
		"registered": "註冊地",
		"org":        "組織",
		"coords":     "位置",
		"missing":    "未檢測到",
		"unknown":    "未知",
		"private":    "私有或保留位址",
		"noreg":      "無公開註冊資訊",
		"footer":     "資料來源  GeoLite2 · MaxMind",
		"probing":    "正在探測 IPv4 / IPv6…",
		"v4no":       "IPv4 無法連線",
		"v6no":       "IPv6 無法連線",
		"imgapi":     "圖片介面",
		"jsonapi":    "資料介面",
	},
}

func tr(lg lang, key string) string {
	if m, ok := dict[lg]; ok {
		if s := m[key]; s != "" {
			return s
		}
	}
	if s := dict[langEN][key]; s != "" {
		return s
	}
	return key
}

func htmlLang(lg lang) string {
	switch lg {
	case langHans:
		return "zh-CN"
	case langHant:
		return "zh-Hant"
	default:
		return "en"
	}
}

func detectLang(r *http.Request) lang {
	if r == nil {
		return langEN
	}
	if lg, ok := matchOne(r.URL.Query().Get("lang")); ok {
		return lg
	}
	if lg, ok := matchAccept(r.Header.Get("Accept-Language")); ok {
		return lg
	}
	return langEN
}

func matchAccept(header string) (lang, bool) {
	header = strings.TrimSpace(header)
	if header == "" {
		return "", false
	}
	type cand struct {
		q  float64
		i  int
		lg lang
	}
	var cs []cand
	for i, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		segs := strings.Split(part, ";")
		q := 1.0
		for _, s := range segs[1:] {
			s = strings.TrimSpace(s)
			if len(s) > 2 && strings.EqualFold(s[:2], "q=") {
				if v, err := strconv.ParseFloat(s[2:], 64); err == nil {
					q = v
				}
			}
		}
		if q <= 0 {
			continue
		}
		lg, ok := matchOne(segs[0])
		if !ok {
			continue
		}
		cs = append(cs, cand{q: q, i: i, lg: lg})
	}
	if len(cs) == 0 {
		return "", false
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].q == cs[j].q {
			return cs[i].i < cs[j].i
		}
		return cs[i].q > cs[j].q
	})
	return cs[0].lg, true
}

func matchOne(tag string) (lang, bool) {
	tag = strings.ToLower(strings.TrimSpace(tag))
	if i := strings.IndexByte(tag, ';'); i >= 0 {
		tag = strings.TrimSpace(tag[:i])
	}
	switch {
	case tag == "" || tag == "*":
		return "", false
	case tag == "en" || strings.HasPrefix(tag, "en-"):
		return langEN, true
	case tag == "zh-hant" || strings.HasPrefix(tag, "zh-hant-") ||
		tag == "zh-tw" || strings.HasPrefix(tag, "zh-tw-") ||
		tag == "zh-hk" || strings.HasPrefix(tag, "zh-hk-") ||
		tag == "zh-mo" || strings.HasPrefix(tag, "zh-mo-"):
		return langHant, true
	case tag == "zh" || strings.HasPrefix(tag, "zh-"):
		return langHans, true
	default:
		return "", false
	}
}

func nameKeys(lg lang) []string {
	switch lg {
	case langHant:
		return []string{"zh-TW", "zh-HK", "zh-Hant", "zh-CN", "zh", "en"}
	case langHans:
		return []string{"zh-CN", "zh", "en"}
	default:
		return []string{"en", "zh-CN", "zh"}
	}
}
