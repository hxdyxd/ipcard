package main

import (
	"net"
	"strings"
	"sync"

	_ "embed"
)

//go:embed cf/ips-v4
var cf4raw string

//go:embed cf/ips-v6
var cf6raw string

var (
	cfOnce sync.Once
	cfNets []*net.IPNet
)

func cloudflareNets() []*net.IPNet {
	cfOnce.Do(func() {
		for _, cidr := range strings.Fields(cf4raw + "\n" + cf6raw) {
			_, n, err := net.ParseCIDR(cidr)
			if err == nil {
				cfNets = append(cfNets, n)
			}
		}
	})
	return cfNets
}

func fromCloudflare(ip net.IP) bool {
	if ip == nil {
		return false
	}
	for _, n := range cloudflareNets() {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}
