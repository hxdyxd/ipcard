package main

import "net"
import "testing"

func TestCloudflareRanges(t *testing.T) {
	if len(cloudflareNets()) < 15 {
		t.Fatalf("ranges %d", len(cloudflareNets()))
	}
	if !fromCloudflare(net.ParseIP("104.23.107.55")) || !fromCloudflare(net.ParseIP("172.68.15.137")) {
		t.Fatal("expected cloudflare address")
	}
	if fromCloudflare(net.ParseIP("8.8.8.8")) || fromCloudflare(net.ParseIP("203.0.113.10")) {
		t.Fatal("not cloudflare")
	}
	if !fromCloudflare(net.ParseIP("2606:4700:4700::1111")) {
		t.Fatal("expected cloudflare v6")
	}
}
