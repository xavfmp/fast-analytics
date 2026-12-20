// Package bots decides whether a hit comes from an automated client.
package bots

import (
	"strings"

	"fastanalytics/internal/enrich/geo"
	"fastanalytics/internal/enrich/ua"
)

// datacenterASNs lists large hosting/cloud providers whose address space
// almost never carries real visitors.
var datacenterASNs = map[uint32]bool{
	16509: true, 14618: true, // Amazon
	15169: true, 396982: true, 19527: true, // Google
	8075:   true,              // Microsoft Azure
	14061:  true,              // DigitalOcean
	16276:  true,              // OVH
	24940:  true,              // Hetzner
	63949:  true,              // Akamai / Linode
	20473:  true,              // Vultr
	45102:  true,              // Alibaba Cloud
	132203: true,              // Tencent Cloud
	31898:  true,              // Oracle Cloud
	12876:  true,              // Scaleway
	51167:  true,              // Contabo
	60781:  true, 28753: true, // Leaseweb
}

var uaMarkers = []string{
	"headlesschrome", "phantomjs", "python-requests", "python-urllib", "curl/", "wget/", "go-http-client",
	"java/", "libwww-perl", "scrapy", "httpclient", "bot/", "bot;", "bot)", "bot+", "crawl", "spider", "slurp", "lighthouse",
}

func IsDatacenterASN(asn uint32) bool { return datacenterASNs[asn] }

// Reject reports whether the hit must be dropped.
func Reject(r ua.Result, g geo.Geo, rawUA string) bool {
	if strings.TrimSpace(rawUA) == "" || r.IsBot || IsDatacenterASN(g.ASN) {
		return true
	}
	l := strings.ToLower(rawUA)
	for _, m := range uaMarkers {
		if strings.Contains(l, m) {
			return true
		}
	}
	return false
}
