package parse

import "testing"

func TestParseColon(t *testing.T) {
	m, err := Parse("aa:bb:cc:dd:ee:ff")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.String() != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("unexpected parse: %s", m.String())
	}
}

func TestParseHyphen(t *testing.T) {
	m, err := Parse("AA-BB-CC-DD-EE-FF")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.String() != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("expected lower-case canonical, got %s", m.String())
	}
}

func TestParsePlain(t *testing.T) {
	m, err := Parse("aabbccddeeff")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.String() != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("unexpected parse: %s", m.String())
	}
}

func TestParseCisco(t *testing.T) {
	m, err := Parse("aabb.ccdd.eeff")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.String() != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("unexpected parse: %s", m.String())
	}
}

func TestParseUpper(t *testing.T) {
	m, err := Parse("AA:BB:CC:DD:EE:FF")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.String() != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("expected lower-case canonical, got %s", m.String())
	}
}

func TestParseInvalidLen(t *testing.T) {
	if _, err := Parse("aa:bb:cc:dd:ee"); err == nil {
		t.Fatalf("expected error for 5 octets")
	}
}

func TestParseInvalidHex(t *testing.T) {
	if _, err := Parse("zz:bb:cc:dd:ee:ff"); err == nil {
		t.Fatalf("expected error for non-hex octet")
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse(""); err == nil {
		t.Fatalf("expected error for empty input")
	}
}
