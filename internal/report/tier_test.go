package report

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nizartuanku/topolight/internal/model"
	"github.com/nizartuanku/topolight/internal/reportkit"
	"github.com/nizartuanku/topolight/internal/store"
	"github.com/nizartuanku/topolight/internal/tsdb"
)

// tierEnv is a store with enough devices that the PDF report runs to several pages.
func tierEnv(t *testing.T, devices int) (Deps, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := tsdb.Open(dir+"/tsdb", tsdb.Options{RawDays: 7, RetentionDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	now := time.Now()
	st.PutSite(model.Site{ID: "s1", Name: "HQ"})
	for i := 0; i < devices; i++ {
		n := fmt.Sprintf("sw%03d", i)
		st.PutDevice(model.Device{ID: "d" + n, SiteID: "s1", Name: n, IP: fmt.Sprintf("10.0.%d.%d", i/250, i%250+1), Monitored: true, Role: model.RoleAccess, Vendor: "Cisco", Status: model.StatusUp, Created: now.Add(-72 * time.Hour)})
	}
	return Deps{Store: st, DB: db, Instance: "lab"}, dir
}

var tierReport = model.Report{ID: "rpt_tier", Name: "Weekly network report", Period: "7d", Sections: []string{"availability", "alerts", "inventory"}, Enabled: true}

func TestFreeReportIsWatermarkedOnEveryPage(t *testing.T) {
	d, _ := tierEnv(t, 150)
	res := Generate(d, tierReport, time.Now())
	pdf, err := PDF(res, d.Instance, reportkit.Options{Edition: reportkit.Free})
	if err != nil {
		t.Fatal(err)
	}
	pages := reportkit.PDFPageTexts(pdf)
	if len(pages) < 4 {
		t.Fatalf("want a multi-page report, got %d page(s)", len(pages))
	}
	for i, p := range pages {
		if strings.Count(p, "Free edition · hexwardlabs.com") != 2 {
			t.Errorf("page %d of %d: watermark must be in the header and the footer", i+1, len(pages))
		}
	}
	if !strings.Contains(strings.Join(pages, "\n"), "sw149") {
		t.Error("the free report must still be complete")
	}
	page := HTML(res, d.Instance, reportkit.Options{Edition: reportkit.Free})
	if !strings.Contains(page, `data-hx-watermark="header"`) || !strings.Contains(page, `data-hx-watermark="footer"`) || !strings.Contains(page, "sw149") {
		t.Error("free HTML: watermark in header and footer, full content")
	}
}

func TestPaidReportIsClean(t *testing.T) {
	d, _ := tierEnv(t, 150)
	res := Generate(d, tierReport, time.Now())
	for _, e := range []reportkit.Edition{reportkit.Pro, reportkit.Team} {
		pdf, err := PDF(res, d.Instance, reportkit.Options{Edition: e})
		if err != nil {
			t.Fatal(err)
		}
		for i, p := range reportkit.PDFPageTexts(pdf) {
			if strings.Contains(p, "Free edition") || strings.Contains(p, "hexwardlabs.com") {
				t.Errorf("%s page %d carries the watermark", e, i+1)
			}
		}
		if page := HTML(res, d.Instance, reportkit.Options{Edition: e}); strings.Contains(page, "Free edition") || strings.Contains(page, "data-hx-watermark") {
			t.Errorf("%s HTML carries the watermark", e)
		}
	}
}

func TestTeamReportUsesClientBranding(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 48, 16))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	img.Set(3, 3, color.RGBA{10, 80, 200, 255})
	var logo bytes.Buffer
	if err := png.Encode(&logo, img); err != nil {
		t.Fatal(err)
	}
	d, _ := tierEnv(t, 60)
	res := Generate(d, tierReport, time.Now())
	o := reportkit.Options{Edition: reportkit.Team, Branding: reportkit.Branding{Company: "Acme Networks", Logo: logo.Bytes()}}
	page := HTML(res, d.Instance, o)
	if !strings.Contains(page, "data:image/png;base64,") || !strings.Contains(page, "Acme Networks") || strings.Contains(page, "TopoLight") {
		t.Error("team HTML: client logo and name, no TopoLight byline")
	}
	pdf, err := PDF(res, d.Instance, o)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(pdf, []byte("/Subtype /Image")) {
		t.Error("team PDF has no logo")
	}
	for i, p := range reportkit.PDFPageTexts(pdf) {
		if !strings.Contains(p, "Acme Networks") || strings.Contains(p, "TopoLight") {
			t.Errorf("team PDF page %d: client name in, TopoLight out", i+1)
		}
	}
	// the same branding on a Pro licence changes nothing
	o.Edition = reportkit.Pro
	if page := HTML(res, d.Instance, o); strings.Contains(page, "Acme Networks") {
		t.Error("white-label applied on Pro")
	}
}

func TestScheduleNeedsPaidEdition(t *testing.T) {
	d, dir := tierEnv(t, 5)
	rep := tierReport
	rep.Schedule, rep.Hour = "daily", 7
	d.Store.PutReport(rep)
	edition := reportkit.Free
	r := NewRunner(d, nil, dir)
	r.Edition = func() reportkit.Edition { return edition }

	r.skipUnlicensed(rep)
	cur, _ := d.Store.Report(rep.ID)
	if !strings.HasPrefix(cur.LastErr, "Scheduled reports are a Pro feature: https://whop.com/nizar-tuanku/topolight?") || !strings.Contains(cur.LastErr, "utm_campaign=scheduled-reports") || strings.Contains(cur.LastErr, "\n") {
		t.Fatalf("free schedule notice: %q", cur.LastErr)
	}
	if len(r.List(rep.ID)) != 0 {
		t.Fatal("a free schedule produced a report")
	}

	// on demand still works in Free, watermarked
	if _, file, err := r.RunReport(rep, time.Now().Add(-2*time.Hour), false); err != nil || file == "" {
		t.Fatalf("on-demand run in Free: %v %q", err, file)
	} else if b, _ := r.Read(file); !strings.Contains(string(b), reportkit.Watermark) {
		t.Fatal("stored free report has no watermark")
	}
	cur, _ = d.Store.Report(rep.ID)
	if cur.LastErr != "" {
		t.Fatalf("a successful run must clear the notice, got %q", cur.LastErr)
	}

	// Pro: stored copy is clean, and two runs can be compared
	edition = reportkit.Pro
	if _, ok, _ := r.Compare(rep.ID); ok {
		t.Fatal("comparison with a single stored run")
	}
	d.Store.PutDevice(model.Device{ID: "dnew", SiteID: "s1", Name: "new-core", IP: "10.9.9.9", Monitored: true, Role: model.RoleCore, Vendor: "Arista", Status: model.StatusUp, Created: time.Now().Add(-time.Hour)})
	_, file, err := r.RunReport(rep, time.Now(), false)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := r.Read(file); strings.Contains(string(b), "Free edition") {
		t.Fatal("stored Pro report is watermarked")
	}
	cmp, ok, err := r.Compare(rep.ID)
	if err != nil || !ok {
		t.Fatalf("compare: ok=%v err=%v", ok, err)
	}
	found := false
	for _, tb := range cmp.Tables {
		for _, row := range tb.Rows {
			if row[0] == "Added" && row[1] == "new-core" {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("comparison does not list the added device: %+v", cmp.Tables)
	}
	// pruning removes the snapshot with its report
	r.Keep = 1
	r.prune(rep.ID)
	left, _ := filepath.Glob(filepath.Join(dir, "reports", rep.ID+"-*"))
	if len(left) != 2 {
		names, _ := os.ReadDir(filepath.Join(dir, "reports"))
		t.Errorf("after prune want 1 report + 1 snapshot, got %d files (%v)", len(left), names)
	}
}
