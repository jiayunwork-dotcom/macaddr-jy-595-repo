// Package format renders a MAC address in different notations.
package format

import (
	"fmt"
	"strings"

	"macaddr/internal/parse"
)

// Rendering styles.
const (
	Colon  = "colon"
	Hyphen = "hyphen"
	Plain  = "plain"
	Cisco  = "cisco"
)

// Format renders m in the requested style: colon (aa:bb:..), hyphen
// (aa-bb-..), plain (aabbccddeeff), or Cisco (aabb.ccdd.eeff). When upper is
// true the hexadecimal digits are rendered in upper case.
func Format(m parse.MAC, style string, upper bool) string {
	b := m.Bytes
	var body string
	switch style {
	case Hyphen:
		body = fmt.Sprintf("%02x-%02x-%02x-%02x-%02x-%02x", b[0], b[1], b[2], b[3], b[4], b[5])
	case Plain:
		body = fmt.Sprintf("%02x%02x%02x%02x%02x%02x", b[0], b[1], b[2], b[3], b[4], b[5])
	case Cisco:
		body = fmt.Sprintf("%02x%02x.%02x%02x.%02x%02x", b[0], b[1], b[2], b[3], b[4], b[5])
	default: // colon
		body = fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", b[0], b[1], b[2], b[3], b[4], b[5])
	}
	if upper {
		return strings.ToUpper(body)
	}
	return body
}
