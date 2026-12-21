package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nizartuanku/topolight/internal/license"
	"github.com/nizartuanku/topolight/internal/report"
	"github.com/nizartuanku/topolight/internal/reportkit"
	"github.com/nizartuanku/topolight/internal/webui"
)

const reportUsage = `usage: topolight report schedule -every daily|weekly|monthly [flags]

Creates a scheduled report on a running TopoLight (Pro and Team).

  -every    daily, weekly (Monday) or monthly (1st)
  -hour     local hour the report runs, 0-23 (default 7)
  -name     report name (default "Scheduled network report")
  -period   24h, 7d or 30d (default 7d)
  -to       comma-separated e-mail recipients (needs the SMTP flags on the server)
  -url      console URL (default http://127.0.0.1:8433)
  -token    API token with the operator role, from Admin -> API tokens (or TOPOLIGHT_API_TOKEN)
  -data     data directory, to read the licence (default ~/.topolight)
  -license  licence key (or TOPOLIGHT_LICENSE, or <data>/license.key)
`

// reportCmd implements "topolight report ...". It returns the exit code.
func reportCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "schedule" {
		fmt.Fprint(stderr, reportUsage)
		return 2
	}
	fs := flag.NewFlagSet("topolight report schedule", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, reportUsage) }
	var (
		every  = fs.String("every", "", "")
		hour   = fs.Int("hour", 7, "")
		name   = fs.String("name", "Scheduled network report", "")
		period = fs.String("period", "7d", "")
		to     = fs.String("to", "", "")
		url    = fs.String("url", fmt.Sprintf("http://127.0.0.1:%d", 8433), "")
		token  = fs.String("token", os.Getenv("TOPOLIGHT_API_TOKEN"), "")
		data   = fs.String("data", defaultDataDir(), "")
		licKey = fs.String("license", os.Getenv("TOPOLIGHT_LICENSE"), "")
	)
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}

	// The edition is checked first, so a Free install gets the one line it
	// needs and nothing else. The server enforces the same rule on its API.
	key := strings.TrimSpace(*licKey)
	if key == "" {
		key = webui.ReadLicenseKey(*data)
	}
	instance := ""
	if b, err := os.ReadFile(filepath.Join(*data, license.InstanceFile)); err == nil {
		instance = license.NormalizeInstance(string(b))
	}
	if !license.Resolve(key, instance).Caps.ReportSchedule {
		fmt.Fprintln(stderr, reportkit.UpgradeLine(report.Slug, reportkit.FeatureSchedule))
		return 2
	}

	switch *every {
	case "daily", "weekly", "monthly":
	default:
		fmt.Fprintln(stderr, "topolight: -every must be daily, weekly or monthly")
		return 2
	}
	if *hour < 0 || *hour > 23 {
		fmt.Fprintln(stderr, "topolight: -hour must be 0 to 23")
		return 2
	}
	switch *period {
	case "24h", "7d", "30d":
	default:
		fmt.Fprintln(stderr, "topolight: -period must be 24h, 7d or 30d")
		return 2
	}
	if strings.TrimSpace(*token) == "" {
		fmt.Fprintln(stderr, "topolight: an API token is needed: create one with the operator role under Admin -> API tokens and pass -token or TOPOLIGHT_API_TOKEN")
		return 2
	}
	var rcpt []string
	for _, e := range strings.Split(*to, ",") {
		if e = strings.TrimSpace(e); e != "" {
			rcpt = append(rcpt, e)
		}
	}
	body, _ := json.Marshal(map[string]any{"name": *name, "period": *period, "schedule": *every, "hour": *hour, "email_to": rcpt})
	req, err := http.NewRequest("POST", strings.TrimRight(*url, "/")+"/api/reports", bytes.NewReader(body))
	if err != nil {
		fmt.Fprintln(stderr, "topolight: "+err.Error())
		return 1
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(*token))
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		fmt.Fprintln(stderr, "topolight: cannot reach the console at "+*url+": "+err.Error())
		return 1
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		ID    string `json:"id"`
		Error string `json:"error"`
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode != http.StatusOK {
		msg := out.Error
		if msg == "" {
			msg = resp.Status
		}
		fmt.Fprintln(stderr, "topolight: "+msg)
		return 1
	}
	fmt.Fprintf(stdout, "Scheduled %q: %s at %02d:00, period %s (report %s). Copies are kept under <data>/reports.\n", *name, *every, *hour, *period, out.ID)
	return 0
}
