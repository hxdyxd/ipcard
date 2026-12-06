package main

import (
	"net"
	"strings"
)

func parseIP(s string) net.IP {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "[]")
	if s == "" {
		return nil
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	return net.ParseIP(s)
}

func normalizeIP(ip net.IP) net.IP {
	if ip == nil {
		return nil
	}
	if v4 := ip.To4(); v4 != nil {
		return v4
	}
	return ip
}

func isPublic(ip net.IP) bool {
	if ip == nil {
		return false
	}
	ip = normalizeIP(ip)
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	return true
}

func remoteIP(rRemoteAddr string) net.IP {
	host, _, err := net.SplitHostPort(rRemoteAddr)
	if err != nil {
		host = rRemoteAddr
	}
	return parseIP(host)
}
