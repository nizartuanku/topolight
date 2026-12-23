package state

import (
	"testing"
	"time"

	"github.com/nizartuanku/topolight/internal/model"
	"github.com/nizartuanku/topolight/internal/store"
)

// A poll of either end of a link updates the load per direction, and the
// direction does not flip with the end that was polled.
func TestPollSetsLinkLoadPerDirection(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now()
	st.PutLink(model.Link{ID: "l1", ADevice: "dev1", AIf: "e1", BDevice: "dev2", BIf: "e9", Confidence: 1, FirstSeen: now, LastSeen: now})
	eng := New(st)
	eng.updateLinkStatus(model.Interface{DeviceID: "dev1", Name: "E1"}, model.StatusUp, model.InterfaceSample{HaveRates: true, OutUtil: 30, InUtil: 4})
	l, _ := st.Link("l1")
	if l.UtilAB != 30 || l.UtilBA != 4 || l.Util != 30 {
		t.Fatalf("after polling A: ab=%v ba=%v util=%v", l.UtilAB, l.UtilBA, l.Util)
	}
	eng.updateLinkStatus(model.Interface{DeviceID: "dev2", Name: "e9"}, model.StatusUp, model.InterfaceSample{HaveRates: true, InUtil: 31, OutUtil: 5})
	l, _ = st.Link("l1")
	if l.UtilAB != 31 || l.UtilBA != 5 {
		t.Fatalf("after polling B: ab=%v ba=%v", l.UtilAB, l.UtilBA)
	}
	// A poll without rates (first sample) leaves the last known load alone.
	eng.updateLinkStatus(model.Interface{DeviceID: "dev1", Name: "e1"}, model.StatusUp, model.InterfaceSample{})
	if l, _ = st.Link("l1"); l.UtilAB != 31 || l.UtilBA != 5 {
		t.Fatalf("a poll without rates changed the load: ab=%v ba=%v", l.UtilAB, l.UtilBA)
	}
}
