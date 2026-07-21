package variables1

import "testing"

func TestXValue(t *testing.T) {
	if XValue() != 5 {
		t.Fatalf("XValue() = %d, want 5", XValue())
	}
}
