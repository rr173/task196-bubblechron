package sample

import "testing"

func TestFingerprintIsStableAndSensitiveToPhysicalInputs(t *testing.T) {
	base := Fingerprint("slice-1", 10, 0.8, 1.2, 900, -30)
	if base == "" || base != Fingerprint("slice-1", 10, 0.8, 1.2, 900, -30) {
		t.Fatalf("fingerprint is not stable: %q", base)
	}
	if base == Fingerprint("slice-1", 11, 0.8, 1.2, 900, -30) {
		t.Fatal("bubble count must affect fingerprint")
	}
}
