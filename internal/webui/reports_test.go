package webui

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nizartuanku/topolight/internal/license"
	"github.com/nizartuanku/topolight/internal/model"
	"github.com/nizartuanku/topolight/internal/report"
	"github.com/nizartuanku/topolight/internal/reportkit"
	"github.com/nizartuanku/topolight/internal/store"
	"github.com/nizartuanku/topolight/internal/tsdb"
)

type reportEnv struct {
	tier   license.Tier
	api    *httptest.Server
	cookie *http.Cookie
}

func newReportEnv(t *testing.T) *reportEnv {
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
	st.PutSite(model.Site{ID: "s1", Name: "HQ"})
	st.PutDevice(model.Device{ID: "d1", SiteID: "s1", Name: "core-sw1", IP: "10.0.0.1", Monitored: true, Role: model.RoleCore, Status: model.StatusUp, Created: time.Now().Add(-48 * time.Hour)})
	st.PutUser(model.User{ID: "u1", Name: "ops", Role: "operator", Created: time.Now()})
	env := &reportEnv{tier: license.TierFree}
	rp := report.NewRunner(report.Deps{Store: st, DB: db, Instance: "lab"}, nil, dir)
	rp.Edition = func() reportkit.Edition { return reportkit.ParseEdition(string(env.tier)) }
	s := New(Deps{Store: st, DB: db, Reports: rp, Started: time.Now(), License: func() license.State {
		return license.State{Tier: env.tier, Caps: license.CapsFor(env.tier)}
	}})
	sess, err := s.sessions.Create("u1", "ops", "operator")
	if err != nil {
		t.Fatal(err)
	}
	env.cookie = &http.Cookie{Name: "topolight_session", Value: sess.Token}
	env.api = httptest.NewServer(s.Handler())
	t.Cleanup(env.api.Close)
	return env
}

func (e *reportEnv) do(t *testing.T, method, path, body string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, e.api.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(e.cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

const reportBody = `{"name":"Weekly","period":"7d","sections":["availability","inventory"],"schedule":%q,"hour":7}`

func TestReportTiersOverAPI(t *testing.T) {
	e := newReportEnv(t)

	// Free: a schedule is refused with one line that carries the Whop link and UTM
	code, body := e.do(t, "POST", "/api/reports", strings.Replace(reportBody, "%q", `"weekly"`, 1))
	var apiErr struct {
		Error string `json:"error"`
	}
	json.Unmarshal([]byte(body), &apiErr)
	if code != http.StatusPaymentRequired {
		t.Fatalf("free schedule: HTTP %d %s", code, body)
	}
	if !strings.HasPrefix(apiErr.Error, "Scheduled reports are a Pro feature: https://whop.com/nizar-tuanku/topolight?") ||
		!strings.Contains(apiErr.Error, "utm_source=app") || !strings.Contains(apiErr.Error, "utm_campaign=scheduled-reports") || strings.ContainsAny(apiErr.Error, "\r\n") {
		t.Fatalf("free schedule message: %q", apiErr.Error)
	}
	// ...and nothing else is blocked: the same report saves on demand and runs
	code, body = e.do(t, "POST", "/api/reports", strings.Replace(reportBody, "%q", `""`, 1))
	var rep model.Report
	json.Unmarshal([]byte(body), &rep)
	if code != 200 || rep.ID == "" {
		t.Fatalf("free on-demand report: HTTP %d %s", code, body)
	}
	if code, body = e.do(t, "POST", "/api/reports/"+rep.ID+"/run", "{}"); code != 200 || !strings.Contains(body, `"ok":true`) {
		t.Fatalf("free run: HTTP %d %s", code, body)
	}

	// Free exports: complete, watermarked in HTML and on every PDF page; CSV and JSON untouched
	code, page := e.do(t, "GET", "/api/reports/preview?sections=availability,inventory", "")
	if code != 200 || strings.Count(page, reportkit.Watermark) != 2 || !strings.Contains(page, "core-sw1") {
		t.Fatalf("free HTML preview: HTTP %d, %d watermark(s)", code, strings.Count(page, reportkit.Watermark))
	}
	code, pdf := e.do(t, "GET", "/api/reports/preview?sections=availability,inventory&format=pdf", "")
	if code != 200 || !strings.HasPrefix(pdf, "%PDF-") {
		t.Fatalf("free PDF preview: HTTP %d", code)
	}
	for i, p := range reportkit.PDFPageTexts([]byte(pdf)) {
		if strings.Count(p, reportkit.Watermark) != 2 {
			t.Errorf("free PDF page %d: watermark missing from header or footer", i+1)
		}
	}
	if code, csv := e.do(t, "GET", "/api/reports/preview?sections=inventory&format=csv", ""); code != 200 || strings.Contains(csv, "Free edition") || !strings.Contains(csv, "core-sw1") {
		t.Fatalf("free CSV: HTTP %d %q", code, csv)
	}

	// Free: comparison is refused with its own line
	code, body = e.do(t, "GET", "/api/reports/compare/"+rep.ID, "")
	if code != http.StatusPaymentRequired || !strings.Contains(body, "Comparison reports are a Pro feature: https://whop.com/nizar-tuanku/topolight?") || !strings.Contains(body, "utm_campaign=comparison-reports") {
		t.Fatalf("free compare: HTTP %d %s", code, body)
	}

	// Pro: clean exports, schedule accepted, comparison after a second run
	e.tier = license.TierPro
	if _, page = e.do(t, "GET", "/api/reports/preview?sections=availability,inventory", ""); strings.Contains(page, "Free edition") {
		t.Fatal("Pro HTML is watermarked")
	}
	_, pdf = e.do(t, "GET", "/api/reports/preview?sections=availability,inventory&format=pdf", "")
	if bytes.Contains([]byte(pdf), []byte("Free edition")) || !strings.HasPrefix(pdf, "%PDF-") {
		t.Fatal("Pro PDF is watermarked")
	}
	if code, body = e.do(t, "PUT", "/api/reports/"+rep.ID, strings.Replace(reportBody, "%q", `"weekly"`, 1)); code != 200 || !strings.Contains(body, `"schedule":"weekly"`) {
		t.Fatalf("Pro schedule: HTTP %d %s", code, body)
	}
	if code, body = e.do(t, "GET", "/api/reports/compare/"+rep.ID, ""); code != http.StatusConflict {
		t.Fatalf("compare with one run: HTTP %d %s", code, body)
	}
	time.Sleep(1100 * time.Millisecond) // stored runs are named to the second
	e.do(t, "POST", "/api/reports/"+rep.ID+"/run", "{}")
	if code, page = e.do(t, "GET", "/api/reports/compare/"+rep.ID, ""); code != 200 || !strings.Contains(page, "comparison") || strings.Contains(page, "Free edition") {
		t.Fatalf("Pro compare: HTTP %d", code)
	}
	if code, pdf = e.do(t, "GET", "/api/reports/compare/"+rep.ID+"?format=pdf", ""); code != 200 || !strings.HasPrefix(pdf, "%PDF-") {
		t.Fatalf("Pro compare PDF: HTTP %d", code)
	}
}
