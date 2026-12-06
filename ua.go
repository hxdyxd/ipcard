package main

import "strings"

type clientUA struct {
	Browser    string
	BrowserVer string
	OS         string
	OSVer      string
	Device     string
	Bot        bool
	BotName    string
}

func parseClient(ua, mobileHint, platform string) clientUA {
	ua = strings.TrimSpace(ua)
	var c clientUA
	if ua == "" && platform == "" && mobileHint == "" {
		c.Device = "unknown"
		c.Browser = "unknown"
		c.OS = "unknown"
		return c
	}
	low := strings.ToLower(ua)
	if name, ok := botName(low); ok {
		c.Bot = true
		c.BotName = name
		c.Browser = name
		c.Device = "bot"
		c.OS, c.OSVer = detectOS(ua, low)
		if c.OS == "" {
			c.OS = "unknown"
		}
		return c
	}
	c.Browser, c.BrowserVer = detectBrowser(ua, low)
	c.OS, c.OSVer = detectOS(ua, low)
	c.Device = detectDevice(low)
	if platform != "" && (c.OS == "" || c.OS == "unknown") {
		c.OS = strings.Trim(platform, `"`)
	}
	switch strings.TrimSpace(mobileHint) {
	case "?1":
		if c.Device == "desktop" || c.Device == "unknown" {
			c.Device = "mobile"
		}
	case "?0":
		if c.Device == "unknown" {
			c.Device = "desktop"
		}
	}
	if c.Browser == "" {
		c.Browser = "unknown"
	}
	if c.OS == "" {
		c.OS = "unknown"
	}
	if c.Device == "" {
		c.Device = "desktop"
	}
	return c
}

func botName(low string) (string, bool) {
	switch {
	case strings.Contains(low, "googlebot"):
		return "Googlebot", true
	case strings.Contains(low, "bingbot"):
		return "Bingbot", true
	case strings.Contains(low, "baiduspider"):
		return "Baiduspider", true
	case strings.Contains(low, "yandexbot"):
		return "YandexBot", true
	case strings.Contains(low, "duckduckbot"):
		return "DuckDuckBot", true
	case strings.Contains(low, "applebot"):
		return "Applebot", true
	case strings.Contains(low, "petalbot"):
		return "PetalBot", true
	case strings.Contains(low, "bytespider"):
		return "Bytespider", true
	case strings.Contains(low, "gptbot"):
		return "GPTBot", true
	case strings.Contains(low, "claudebot"):
		return "ClaudeBot", true
	case strings.Contains(low, "ahrefsbot"):
		return "AhrefsBot", true
	case strings.Contains(low, "semrushbot"):
		return "SemrushBot", true
	case strings.Contains(low, "facebookexternalhit"):
		return "Facebook", true
	case strings.Contains(low, "twitterbot"):
		return "Twitterbot", true
	case strings.Contains(low, "telegrambot"):
		return "Telegram", true
	case strings.Contains(low, "slackbot"):
		return "Slackbot", true
	case strings.Contains(low, "discordbot"):
		return "Discordbot", true
	case strings.Contains(low, "headlesschrome"):
		return "HeadlessChrome", true
	case strings.HasPrefix(low, "curl/"):
		return "curl", true
	case strings.HasPrefix(low, "wget/"):
		return "wget", true
	case strings.Contains(low, "python-requests") || strings.Contains(low, "python-urllib") || strings.Contains(low, "aiohttp"):
		return "python", true
	case strings.Contains(low, "go-http-client"):
		return "go-http", true
	case strings.Contains(low, "okhttp"):
		return "okhttp", true
	case strings.Contains(low, "spider") || strings.Contains(low, "crawler") || strings.HasSuffix(low, "bot") || strings.Contains(low, "bot/") || strings.Contains(low, "bot;"):
		return "bot", true
	default:
		return "", false
	}
}

func detectBrowser(ua, low string) (string, string) {
	switch {
	case strings.Contains(low, "edg/"):
		return "Edge", verAfter(ua, "Edg/")
	case strings.Contains(low, "opr/") || strings.Contains(low, "opera"):
		if v := verAfter(ua, "OPR/"); v != "" {
			return "Opera", v
		}
		return "Opera", verAfter(ua, "Opera/")
	case strings.Contains(low, "samsungbrowser/"):
		return "Samsung Internet", verAfter(ua, "SamsungBrowser/")
	case strings.Contains(low, "ucbrowser/"):
		return "UC Browser", verAfter(ua, "UCBrowser/")
	case strings.Contains(low, "qqbrowser/"):
		return "QQ Browser", verAfter(ua, "QQBrowser/")
	case strings.Contains(low, "micromessenger/"):
		return "WeChat", verAfter(ua, "MicroMessenger/")
	case strings.Contains(low, "firefox/") || strings.Contains(low, "fxios/"):
		if v := verAfter(ua, "FxiOS/"); v != "" {
			return "Firefox", v
		}
		return "Firefox", verAfter(ua, "Firefox/")
	case strings.Contains(low, "chrome/") || strings.Contains(low, "crios/"):
		if v := verAfter(ua, "CriOS/"); v != "" {
			return "Chrome", v
		}
		return "Chrome", verAfter(ua, "Chrome/")
	case strings.Contains(low, "version/") && strings.Contains(low, "safari/"):
		return "Safari", verAfter(ua, "Version/")
	default:
		return "", ""
	}
}

func detectOS(ua, low string) (string, string) {
	switch {
	case strings.Contains(low, "android"):
		return "Android", verAfter(ua, "Android ")
	case strings.Contains(low, "iphone") || strings.Contains(low, "ipad") || strings.Contains(low, "ios"):
		ver := verAfter(ua, "OS ")
		ver = strings.ReplaceAll(ver, "_", ".")
		return "iOS", ver
	case strings.Contains(low, "mac os x"):
		ver := verAfter(ua, "Mac OS X ")
		ver = strings.ReplaceAll(ver, "_", ".")
		return "macOS", ver
	case strings.Contains(low, "windows nt"):
		return "Windows", windowsVer(verAfter(ua, "Windows NT "))
	case strings.Contains(low, "cros"):
		return "ChromeOS", verAfter(ua, "CrOS ")
	case strings.Contains(low, "linux"):
		return "Linux", ""
	default:
		return "", ""
	}
}

func windowsVer(v string) string {
	switch v {
	case "10.0":
		return "10"
	case "6.3":
		return "8.1"
	case "6.2":
		return "8"
	case "6.1":
		return "7"
	default:
		return v
	}
}

func detectDevice(low string) string {
	switch {
	case strings.Contains(low, "ipad") || strings.Contains(low, "tablet"):
		return "tablet"
	case strings.Contains(low, "mobi") || strings.Contains(low, "iphone") || strings.Contains(low, "android"):
		return "mobile"
	case low == "":
		return "unknown"
	default:
		return "desktop"
	}
}

func verAfter(ua, token string) string {
	lowUA := strings.ToLower(ua)
	lowTok := strings.ToLower(token)
	i := strings.Index(lowUA, lowTok)
	if i < 0 {
		return ""
	}
	rest := ua[i+len(token):]
	end := 0
	for end < len(rest) {
		c := rest[end]
		if c == '.' || c == '_' || (c >= '0' && c <= '9') {
			end++
			continue
		}
		break
	}
	return strings.Trim(rest[:end], "._")
}
