package domain

import "testing"

func TestValidUUID(t *testing.T) {
	valid := []string{
		"00000000-0000-0000-0000-000000000000",
		"ABCDEFAB-CDEF-ABCD-EFAB-CDEFABCDEFAB",
	}
	for _, value := range valid {
		if !ValidUUID(value) { t.Fatalf("valid UUID rejected: %s", value) }
	}
	invalid := []string{"", "not-a-uuid", "00000000000000000000000000000000", "00000000-0000-0000-0000-00000000000z"}
	for _, value := range invalid {
		if ValidUUID(value) { t.Fatalf("invalid UUID accepted: %s", value) }
	}
}
