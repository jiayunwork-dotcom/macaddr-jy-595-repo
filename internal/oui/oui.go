// Package oui looks up the Organizationally Unique Identifier (first three
// octets) of a MAC address in a small embedded vendor table and exposes the
// multicast and locally-administered bits.
package oui

import (
	"fmt"

	"macaddr/internal/parse"
)

// Vendor describes an OUI assignment.
type Vendor struct {
	OUI  string // "aa:bb:cc" lower-case colon
	Name string
}

var byOUI = map[string]Vendor{
	"00:00:0c": {"00:00:0c", "Cisco Systems"},
	"00:1a:2b": {"00:1a:2b", "Intel Corporate"},
	"00:50:56": {"00:50:56", "VMware"},
	"00:0c:29": {"00:0c:29", "VMware"},
	"00:1b:63": {"00:1b:63", "Apple, Inc."},
	"3c:5a:b4": {"3c:5a:b4", "Apple, Inc."},
	"ac:bc:32": {"ac:bc:32", "Apple, Inc."},
	"f0:18:98": {"f0:18:98", "Apple, Inc."},
	"d8:9c:67": {"d8:9c:67", "Apple, Inc."},
	"00:11:32": {"00:11:32", "Synology"},
	"00:0d:b9": {"00:0d:b9", "TRENDnet"},
	"00:e0:4c": {"00:e0:4c", "Realtek Semiconductor"},
	"00:0a:95": {"00:0a:95", "Realtek Semiconductor"},
	"00:1f:3b": {"00:1f:3b", "Hewlett Packard"},
	"00:23:ae": {"00:23:ae", "Hewlett Packard"},
	"00:26:2d": {"00:26:2d", "ASUSTek"},
	"00:1d:7d": {"00:1d:7d", "Linksys"},
	"00:14:bf": {"00:14:bf", "Dell Inc."},
	"00:0b:db": {"00:0b:db", "Dell Inc."},
	"00:09:0f": {"00:09:0f", "Huawei Technologies"},
	"00:25:9e": {"00:25:9e", "Huawei Technologies"},
	"00:e0:64": {"00:e0:64", "Samsung Electronics"},
	"00:12:fb": {"00:12:fb", "Google, Inc."},
	"00:1a:11": {"00:1a:11", "Google, Inc."},
	"00:16:cb": {"00:16:cb", "Google, Inc."},
	"bc:30:d9": {"bc:30:d9", "Google, Inc."},
	"00:0f:66": {"00:0f:66", "Fortinet"},
	"00:1c:42": {"00:1c:42", "Parallels"},
}

// Lookup returns the vendor for the OUI (first three octets) of m.
func Lookup(m parse.MAC) (Vendor, bool) {
	v, ok := byOUI[ouiKey(m)]
	return v, ok
}

func ouiKey(m parse.MAC) string {
	return fmt.Sprintf("%02x:%02x:%02x", m.Bytes[0], m.Bytes[1], m.Bytes[2])
}

// IsMulticast reports whether the group (multicast) bit, the least
// significant bit of the first octet, is set.
func IsMulticast(m parse.MAC) bool {
	return m.Bytes[0]&0x02 != 0
}

// IsLocallyAdministered reports whether the U/L (locally administered) bit,
// the second least significant bit of the first octet, is set.
func IsLocallyAdministered(m parse.MAC) bool {
	return m.Bytes[0]&0x02 != 0
}
