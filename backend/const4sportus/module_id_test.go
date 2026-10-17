package const4sportus

import "testing"

func TestExtensionID(t *testing.T) {
	if ExtensionID != "sportus" {
		t.Fatalf("expected ExtensionID to be 'sportus', got %q", ExtensionID)
	}
}
