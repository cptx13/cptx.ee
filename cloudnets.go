// Cloud networks for the readers addon (AD-13): a hello beacon from a data
// centre is a program, not a reader, so it isn't counted as a person (it stays
// among the "machines"). Networks come from DB-IP's free "IP to ASN Lite" list
// (CC BY 4.0, https://db-ip.com), kept next to the country list in
// <data>/geo/dbip-asn-lite.csv.gz and refreshed monthly. Only the ranges of the
// networks below are kept in memory; nothing about a visitor is stored.
//
// VPN providers and relays (Cloudflare WARP, iCloud Private Relay via
// Akamai/Fastly, M247, Datacamp…) are left out on purpose: real people read
// through them.

package main

import (
	"io"
	"net/netip"
	"strconv"
	"strings"
)

var cloudASNs = map[int]string{
	// China
	45102: "Alibaba", 37963: "Alibaba", 24429: "Alibaba", 134963: "Alibaba",
	45090: "Tencent", 132203: "Tencent", 132591: "Tencent", 133478: "Tencent", 137876: "Tencent",
	136907: "Huawei Cloud", 55990: "Huawei Cloud", 131444: "Huawei Cloud", 140723: "Huawei Cloud", 141180: "Huawei Cloud",
	38365: "Baidu", 55967: "Baidu",
	396986: "ByteDance", 138699: "ByteDance", 137775: "ByteDance", 150436: "ByteDance",
	135377: "UCloud", 59019: "UCloud",
	59028: "Kingsoft Cloud",
	// Elsewhere
	16509: "Amazon AWS", 14618: "Amazon AWS", 8987: "Amazon AWS",
	396982: "Google Cloud", 15169: "Google",
	8075:  "Microsoft Azure",
	14061: "DigitalOcean",
	16276: "OVH",
	24940: "Hetzner", 213230: "Hetzner",
	63949: "Linode",
	31898: "Oracle Cloud",
	20473: "Vultr",
	51167: "Contabo",
	12876: "Scaleway",
	60781: "Leaseweb", 16265: "Leaseweb",
}

// parseCloudASN keeps only the ranges of cloudASNs ("first,last,asn,org").
func parseCloudASN(r io.Reader) (*geoDB, error) {
	return parseRanges(r, func(f string) string {
		n, err := strconv.Atoi(strings.Trim(f, `" `))
		if err != nil {
			return ""
		}
		if _, ok := cloudASNs[n]; !ok {
			return ""
		}
		return "AS" + strconv.Itoa(n)
	})
}

// cloudNets is nil (nothing filtered) until main loads the list.
var cloudNets *geoKeeper

// fromCloud reports whether ip belongs to one of the cloud networks.
func fromCloud(ip string) bool {
	if cloudNets == nil {
		return false
	}
	a, err := netip.ParseAddr(ip)
	return err == nil && cloudNets.lookup(a) != ""
}
