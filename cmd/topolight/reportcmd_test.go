package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nizartuanku/topolight/internal/license"
)

func TestReportScheduleRefusedInFree(t *testing.T) {
	var out, errb bytes.Buffer
	code := reportCmd([]string{"schedule", "-every", "weekly", "-data", t.TempDir(), "-license", "", "-token", "x"}, &out, &errb)
	if code != 2 || out.Len() != 0 {
		t.Fatalf("exit %d, stdout %q", code, out.String())
	}
	msg := errb.String()
	if strings.Count(msg, "\n") != 1 || !strings.HasSuffix(msg, "\n") {
		t.Fatalf("want exactly one line, got %q", msg)
	}
	for _, want := range []string{"Scheduled reports are a Pro feature: https://whop.com/nizar-tuanku/topolight?", "utm_source=app", "utm_medium=upgrade", "utm_campaign=scheduled-reports"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q: %q", want, msg)
		}
	}
}

func TestReportScheduleWithProKey(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	old := license.IssuerPublicKey
	license.IssuerPublicKey = base64.StdEncoding.EncodeToString(pub)
	t.Cleanup(func() { license.IssuerPublicKey = old })
	key, err := license.Encode(license.Claims{Product: license.Product, Tier: license.TierPro, IssuedAt: time.Now().Unix()}, priv)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &got)
		w.Write([]byte(`{"id":"rpt_1"}`))
	}))
	defer srv.Close()
	var out, errb bytes.Buffer
	code := reportCmd([]string{"schedule", "-every", "monthly", "-hour", "6", "-to", "ops@example.com, cio@example.com", "-data", t.TempDir(), "-license", key, "-url", srv.URL, "-token", "tok123"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if auth != "Bearer tok123" || got["schedule"] != "monthly" || got["hour"] != float64(6) || len(got["email_to"].([]any)) != 2 {
		t.Fatalf("request: auth=%q body=%v", auth, got)
	}
	if !strings.Contains(out.String(), "monthly at 06:00") {
		t.Fatalf("stdout: %q", out.String())
	}
	// a paid key still gets a plain error for a bad flag, not an upgrade line
	errb.Reset()
	if code := reportCmd([]string{"schedule", "-every", "hourly", "-data", t.TempDir(), "-license", key, "-token", "t"}, &out, &errb); code != 2 || strings.Contains(errb.String(), "whop.com") {
		t.Fatalf("bad -every: exit %d %q", code, errb.String())
	}
}
