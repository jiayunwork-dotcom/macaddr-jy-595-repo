package oui

import (
	"testing"

	"macaddr/internal/parse"
)

func TestLookupKnown(t *testing.T) {
	m, err := parse.Parse("00:50:56:ab:cd:ef")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	v, ok := Lookup(m)
	if !ok {
		t.Fatalf("expected to find OUI 00:50:56")
	}
	if v.Name != "VMware" {
		t.Fatalf("expected VMware, got %s", v.Name)
	}
}

func TestLookupUnknown(t *testing.T) {
	m, err := parse.Parse("aa:bb:cc:dd:ee:ff")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := Lookup(m); ok {
		t.Fatalf("did not expect to find vendor for aa:bb:cc")
	}
}

func TestIsMulticast(t *testing.T) {
	mc, _ := parse.Parse("01:00:00:00:00:00")
	if !IsMulticast(mc) {
		t.Fatalf("expected multicast bit set")
	}
	uni, _ := parse.Parse("00:00:00:00:00:00")
	if IsMulticast(uni) {
		t.Fatalf("expected unicast bit clear")
	}
}

func TestIsLocallyAdministered(t *testing.T) {
	local, _ := parse.Parse("02:00:00:00:00:00")
	if !IsLocallyAdministered(local) {
		t.Fatalf("expected locally administered bit set")
	}
	global, _ := parse.Parse("00:00:00:00:00:00")
	if IsLocallyAdministered(global) {
		t.Fatalf("expected globally unique bit clear")
	}
}
