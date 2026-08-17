package format

import (
	"testing"

	"macaddr/internal/parse"
)

func mustParse(t *testing.T, s string) parse.MAC {
	t.Helper()
	m, err := parse.Parse(s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return m
}

func TestFormatColon(t *testing.T) {
	if got := Format(mustParse(t, "AA:BB:CC:DD:EE:FF"), Colon, false); got != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatHyphen(t *testing.T) {
	if got := Format(mustParse(t, "aabbccddeeff"), Hyphen, false); got != "aa-bb-cc-dd-ee-ff" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatPlain(t *testing.T) {
	if got := Format(mustParse(t, "aa:bb:cc:dd:ee:ff"), Plain, false); got != "aabbccddeeff" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatCisco(t *testing.T) {
	if got := Format(mustParse(t, "aa:bb:cc:dd:ee:ff"), Cisco, false); got != "aabb.ccdd.eeff" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatUpper(t *testing.T) {
	if got := Format(mustParse(t, "aabbccddeeff"), Colon, true); got != "AA:BB:CC:DD:EE:FF" {
		t.Fatalf("got %q", got)
	}
}
