package topology

import (
	"testing"

	"github.com/nizartuanku/topolight/internal/model"
)

// Traffic leaving A is traffic entering B. The Traffic overlay draws marks in
// the direction these two numbers say, so they must not be swapped.
func TestLinkLoadPerDirection(t *testing.T) {
	ix := &devIndex{ifByDev: map[string][]model.Interface{
		"a": {{Name: "Gi0/1", SpeedMbps: 1000, OutUtil: 40, InUtil: 5}},
		"b": {{Name: "gi0/2", SpeedMbps: 1000, InUtil: 38, OutUtil: 6}},
	}}
	l := model.Link{ADevice: "a", AIf: "gi0/1", BDevice: "b", BIf: "Gi0/2"}
	speed, util, ab, ba := (&Builder{}).linkSpeedUtil(ix, l)
	if speed != 1000 || util != 40 {
		t.Fatalf("speed %d util %v", speed, util)
	}
	if ab != 40 || ba != 6 {
		t.Fatalf("A to B = %v (want 40), B to A = %v (want 6)", ab, ba)
	}
	// Only the far end is monitored: the direction still comes out right.
	delete(ix.ifByDev, "a")
	if _, _, ab, ba = (&Builder{}).linkSpeedUtil(ix, l); ab != 38 || ba != 6 {
		t.Fatalf("far end only: A to B = %v (want 38), B to A = %v (want 6)", ab, ba)
	}
}
