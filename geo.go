package main

import (
	"fmt"
	"net"
	"strings"

	"github.com/oschwald/geoip2-golang"
)

const attribution = "GeoLite2 Data created by MaxMind, available from https://www.maxmind.com"

type Info struct {
	IP              string  `json:"ip"`
	Version         int     `json:"version"`
	Private         bool    `json:"private,omitempty"`
	Usage           string  `json:"usage,omitempty"`
	Country         string  `json:"country,omitempty"`
	CountryCode     string  `json:"country_code,omitempty"`
	Region          string  `json:"region,omitempty"`
	City            string  `json:"city,omitempty"`
	Registered      string  `json:"registered,omitempty"`
	RegisteredCode  string  `json:"registered_country_code,omitempty"`
	ASN             uint    `json:"asn,omitempty"`
	AS              string  `json:"as,omitempty"`
	Org             string  `json:"org,omitempty"`
	Latitude        float64 `json:"latitude,omitempty"`
	Longitude       float64 `json:"longitude,omitempty"`
	Timezone        string  `json:"timezone,omitempty"`
	AccuracyKM      uint16  `json:"accuracy_km,omitempty"`
	Postal          string  `json:"postal,omitempty"`
	Continent       string  `json:"continent,omitempty"`
	ContinentCode   string  `json:"continent_code,omitempty"`
	Represented     string  `json:"represented,omitempty"`
	RepresentedCode string  `json:"represented_code,omitempty"`
	EU              bool    `json:"eu,omitempty"`
	Lang            string  `json:"lang,omitempty"`
	Attribution     string  `json:"attribution"`
}

func (i Info) asText() string {
	if i.ASN == 0 {
		return ""
	}
	return fmt.Sprintf("AS%d", i.ASN)
}

func (i Info) locLine() string {
	var bits []string
	if i.Latitude != 0 || i.Longitude != 0 {
		bits = append(bits, formatCoord(i.Latitude, i.Longitude))
	}
	if i.Timezone != "" {
		bits = append(bits, i.Timezone)
	}
	if i.AccuracyKM > 0 {
		bits = append(bits, fmt.Sprintf("±%dkm", i.AccuracyKM))
	}
	return strings.Join(bits, " · ")
}

func formatCoord(lat, lon float64) string {
	ns, ew := "N", "E"
	if lat < 0 {
		ns = "S"
		lat = -lat
	}
	if lon < 0 {
		ew = "W"
		lon = -lon
	}
	return fmt.Sprintf("%.2f°%s, %.2f°%s", lat, ns, lon, ew)
}

type geoDB struct {
	city *geoip2.Reader
	asn  *geoip2.Reader
}

func openGeo(cityPath, asnPath string) (*geoDB, error) {
	city, err := geoip2.Open(cityPath)
	if err != nil {
		return nil, fmt.Errorf("open city db: %w", err)
	}
	asn, err := geoip2.Open(asnPath)
	if err != nil {
		city.Close()
		return nil, fmt.Errorf("open asn db: %w", err)
	}
	return &geoDB{city: city, asn: asn}, nil
}

func (g *geoDB) Close() {
	if g == nil {
		return
	}
	if g.city != nil {
		g.city.Close()
	}
	if g.asn != nil {
		g.asn.Close()
	}
}

func (g *geoDB) lookup(ip net.IP, lg lang) Info {
	ip = normalizeIP(ip)
	info := Info{
		IP:          "",
		Version:     4,
		Lang:        string(lg),
		Attribution: attribution,
	}
	if ip == nil {
		info.Private = true
		info.Usage = tr(lg, "unknown")
		info.Registered = tr(lg, "noreg")
		info.Org = tr(lg, "unknown")
		info.AS = tr(lg, "unknown")
		return info
	}
	info.IP = ip.String()
	if ip.To4() == nil {
		info.Version = 6
	}
	if !isPublic(ip) {
		info.Private = true
		info.Usage = tr(lg, "private")
		info.Registered = tr(lg, "noreg")
		info.Org = tr(lg, "unknown")
		info.AS = tr(lg, "unknown")
		return info
	}
	if g == nil || g.city == nil {
		info.Usage = tr(lg, "unknown")
		info.Registered = tr(lg, "unknown")
		info.Org = tr(lg, "unknown")
		info.AS = tr(lg, "unknown")
		return info
	}
	if rec, err := g.city.City(ip); err == nil && rec != nil {
		country := pickName(rec.Country.Names, lg)
		region := ""
		if len(rec.Subdivisions) > 0 {
			region = pickName(rec.Subdivisions[0].Names, lg)
		}
		var extra []string
		for i := 1; i < len(rec.Subdivisions); i++ {
			if s := pickName(rec.Subdivisions[i].Names, lg); s != "" {
				extra = append(extra, s)
			}
		}
		city := pickName(rec.City.Names, lg)
		info.Country = country
		info.CountryCode = rec.Country.IsoCode
		info.Region = region
		info.City = city
		info.Usage = joinPlace(append([]string{country, region}, append(extra, city)...)...)
		info.Registered = pickName(rec.RegisteredCountry.Names, lg)
		info.RegisteredCode = rec.RegisteredCountry.IsoCode
		info.Continent = pickName(rec.Continent.Names, lg)
		info.ContinentCode = rec.Continent.Code
		info.Represented = pickName(rec.RepresentedCountry.Names, lg)
		info.RepresentedCode = rec.RepresentedCountry.IsoCode
		info.EU = rec.Country.IsInEuropeanUnion
		info.Postal = rec.Postal.Code
		if info.Registered == "" {
			info.Registered = tr(lg, "unknown")
		}
		if info.Usage == "" {
			info.Usage = tr(lg, "unknown")
		}
		if rec.Location.Latitude != 0 || rec.Location.Longitude != 0 {
			info.Latitude = rec.Location.Latitude
			info.Longitude = rec.Location.Longitude
		}
		info.Timezone = rec.Location.TimeZone
		info.AccuracyKM = rec.Location.AccuracyRadius
	} else {
		info.Usage = tr(lg, "unknown")
		info.Registered = tr(lg, "unknown")
	}
	if g.asn != nil {
		if rec, err := g.asn.ASN(ip); err == nil && rec != nil {
			info.ASN = rec.AutonomousSystemNumber
			info.Org = strings.TrimSpace(rec.AutonomousSystemOrganization)
			info.AS = info.asText()
		}
	}
	if info.Org == "" {
		info.Org = tr(lg, "unknown")
	}
	if info.AS == "" {
		info.AS = tr(lg, "unknown")
	}
	return info
}

func pickName(names map[string]string, lg lang) string {
	if len(names) == 0 {
		return ""
	}
	for _, k := range nameKeys(lg) {
		if s := strings.TrimSpace(names[k]); s != "" {
			return s
		}
	}
	for _, s := range names {
		if s = strings.TrimSpace(s); s != "" {
			return s
		}
	}
	return ""
}

func joinPlace(parts ...string) string {
	var out []string
	prev := ""
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || p == prev {
			continue
		}
		out = append(out, p)
		prev = p
	}
	return strings.Join(out, " ")
}
