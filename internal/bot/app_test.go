package bot

import "testing"

func TestParseOwnerID(t *testing.T) {
	ownerID, err := parseOwnerID("8166635040")
	if err != nil || ownerID != 8166635040 {
		t.Fatalf("parseOwnerID() = %d, %v", ownerID, err)
	}
	if _, err := parseOwnerID("not-an-id"); err == nil {
		t.Fatal("expected invalid owner ID to fail")
	}
}
