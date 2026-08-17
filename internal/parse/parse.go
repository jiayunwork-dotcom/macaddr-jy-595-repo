// Package parse parses and normalizes MAC-48 addresses.
package parse

import (
	"fmt"
	"strings"
)

// MAC is a 48-bit MAC address.
type MAC struct {
	Bytes [6]byte
}

// Parse normalizes a MAC address written in colon, hyphen, plain, or Cisco
// dotted notation into a MAC, validating that exactly six hexadecimal octets
// are present.
func Parse(s string) (MAC, error) {
	var m MAC
	norm := strings.ReplaceAll(s, "-", ":")
	norm = strings.ReplaceAll(norm, ".", ":")
	parts := strings.Split(norm, ":")
	if len(parts) == 3 {
		// Cisco dotted notation: each part is four hex digits, split into
		// two octets.
		octets := make([]string, 0, 6)
		for _, p := range parts {
			if len(p) != 4 {
				return m, fmt.Errorf("invalid MAC address: %q", s)
			}
			octets = append(octets, p[:2], p[2:])
		}
		parts = octets
	}
	if len(parts) == 1 && len(parts[0]) == 12 {
		// Plain notation with no separators: split into six octet pairs.
		p := parts[0]
		octets := make([]string, 0, 6)
		for i := 0; i < 12; i += 2 {
			octets = append(octets, p[i:i+2])
		}
		parts = octets
	}
	if len(parts) != 6 {
		return m, fmt.Errorf("invalid MAC address: %q", s)
	}
	for i, p := range parts {
		v, err := parseHexOctet(p)
		if err != nil {
			return m, fmt.Errorf("invalid MAC address %q: %v", s, err)
		}
		m.Bytes[i] = v
	}
	return m, nil
}

func parseHexOctet(p string) (byte, error) {
	if len(p) != 2 {
		return 0, fmt.Errorf("octet %q must be 2 hex digits", p)
	}
	var v byte
	for _, r := range p {
		var d byte
		switch {
		case r >= '0' && r <= '9':
			d = byte(r - '0')
		case r >= 'a' && r <= 'f':
			d = byte(r-'a') + 10
		case r >= 'A' && r <= 'F':
			d = byte(r-'A') + 10
		default:
			return 0, fmt.Errorf("non-hex character %q", r)
		}
		v = v*16 + d
	}
	return v, nil
}

// String returns the canonical lowercase colon notation.
func (m MAC) String() string {
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
		m.Bytes[0], m.Bytes[1], m.Bytes[2], m.Bytes[3], m.Bytes[4], m.Bytes[5])
}
