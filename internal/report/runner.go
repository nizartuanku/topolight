package report

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nizartuanku/topolight/internal/model"
	"github.com/nizartuanku/topolight/internal/reportkit"
)

// Slug is TopoLight's product path on Whop, used in upgrade links.
const Slug = "topolight"

// Mailer sends a finished report.
type Mailer interface {
	SendHTML(to []string, subj, html string) error
}

// Runner generates scheduled reports and keeps the last ones on disk.
type Runner struct {
	Deps   Deps
	Mail   Mailer
	dir    string // <data>/reports
	mu     sync.Mutex
	Runs   int64
	Failed int64
	Keep   int // stored reports per definition (default 12)

	// Edition and Branding are read on every run, so a licence pasted in the
	// console takes effect without a restart. Nil means Free, unbranded.
	Edition  func() reportkit.Edition
	Branding func() reportkit.Branding
}

// Options returns how reports are rendered right now.
func (r *Runner) Options() reportkit.Options {
	o := reportkit.Options{Edition: reportkit.Free}
	if r.Edition != nil {
		o.Edition = r.Edition()
	}
	if r.Branding != nil {
		o.Branding = r.Branding()
	}
	return o
}

// NewRunner builds one; dir "" keeps nothing on disk.
func NewRunner(d Deps, mail Mailer, dataDir string) *Runner {
	r := &Runner{Deps: d, Mail: mail, Keep: 12}
	if dataDir != "" {
		r.dir = filepath.Join(dataDir, "reports")
		_ = os.MkdirAll(r.dir, 0o700)
	}
	return r
}

// Run checks every minute whether a scheduled report is due.
func (r *Runner) Run(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			for _, rep := range r.Deps.Store.Reports() {
				if !rep.Enabled || rep.Schedule == "" || !due(rep, now) {
					continue
				}
				if !reportkit.Allowed(r.Options().Edition, reportkit.FeatureSchedule) {
					r.skipUnlicensed(rep)
					continue
				}
				go r.RunReport(rep, now, true)
			}
		}
	}
}

// skipUnlicensed records, once, why a schedule saved under a paid licence (or
// before 0.5.0) no longer fires. The report itself stays and still runs on
// demand.
func (r *Runner) skipUnlicensed(rep model.Report) {
	line := reportkit.UpgradeLine(Slug, reportkit.FeatureSchedule)
	if cur, err := r.Deps.Store.Report(rep.ID); err == nil && cur.LastErr != line {
		cur.LastErr = line
		r.Deps.Store.PutReport(cur)
	}
}

// due decides whether the schedule fires in this minute (local time).
func due(rep model.Report, now time.Time) bool {
	if now.Hour() != rep.Hour || now.Minute() != 0 {
		return false
	}
	if !rep.LastRun.IsZero() && now.Sub(rep.LastRun) < 23*time.Hour {
		return false
	}
	switch rep.Schedule {
	case "daily":
		return true
	case "weekly":
		return now.Weekday() == time.Monday
	case "monthly":
		return now.Day() == 1
	}
	return false
}

// Stored is a report kept on disk.
type Stored struct {
	ReportID string    `json:"report_id"`
	File     string    `json:"file"`
	TS       time.Time `json:"ts"`
	Bytes    int64     `json:"bytes"`
}

// RunReport generates, stores and (when mail is true and recipients exist) mails a report.
func (r *Runner) RunReport(rep model.Report, now time.Time, mail bool) (*Result, string, error) {
	r.mu.Lock()
	r.Runs++
	r.mu.Unlock()
	res := Generate(r.Deps, rep, now)
	page := HTML(res, r.Deps.Instance, r.Options())
	file := ""
	if r.dir != "" {
		stem := rep.ID + "-" + now.UTC().Format("20060102T150405Z")
		file = stem + ".html"
		if err := os.WriteFile(filepath.Join(r.dir, file), []byte(page), 0o600); err == nil {
			// the snapshot is what a later comparison report reads
			if snap, e := reportkit.Snapshot(Kit(res, r.Deps.Instance)); e == nil {
				_ = os.WriteFile(filepath.Join(r.dir, stem+".json"), snap, 0o600)
			}
			r.prune(rep.ID)
		}
	}
	var err error
	if mail && len(rep.EmailTo) > 0 {
		if r.Mail == nil {
			err = fmt.Errorf("no mailer")
		} else {
			err = r.Mail.SendHTML(rep.EmailTo, "["+r.Deps.Instance+"] "+res.Title+" — "+now.Format("2 Jan 2006"), page)
		}
	}
	rep.LastRun = now
	rep.LastErr = ""
	if err != nil {
		rep.LastErr = err.Error()
		r.mu.Lock()
		r.Failed++
		r.mu.Unlock()
	}
	if cur, e := r.Deps.Store.Report(rep.ID); e == nil {
		cur.LastRun, cur.LastErr = rep.LastRun, rep.LastErr
		r.Deps.Store.PutReport(cur)
	}
	return res, file, err
}

func (r *Runner) prune(id string) {
	names, _ := filepath.Glob(filepath.Join(r.dir, id+"-*.html"))
	sort.Strings(names)
	keep := r.Keep
	if keep <= 0 {
		keep = 12
	}
	for len(names) > keep {
		os.Remove(names[0])
		os.Remove(strings.TrimSuffix(names[0], ".html") + ".json")
		names = names[1:]
	}
}

// List returns stored reports, newest first (all definitions when id is "").
func (r *Runner) List(id string) []Stored {
	if r.dir == "" {
		return nil
	}
	pat := "*.html"
	if id != "" {
		pat = id + "-*.html"
	}
	names, _ := filepath.Glob(filepath.Join(r.dir, pat))
	var out []Stored
	for _, n := range names {
		base := filepath.Base(n)
		i := strings.LastIndex(base, "-")
		if i < 0 {
			continue
		}
		ts, err := time.Parse("20060102T150405Z", strings.TrimSuffix(base[i+1:], ".html"))
		if err != nil {
			continue
		}
		var size int64
		if fi, err := os.Stat(n); err == nil {
			size = fi.Size()
		}
		out = append(out, Stored{ReportID: base[:i], File: base, TS: ts, Bytes: size})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TS.After(out[j].TS) })
	return out
}

// Read returns a stored report page.
func (r *Runner) Read(file string) ([]byte, error) {
	if r.dir == "" || strings.ContainsAny(file, "/\\") || !strings.HasSuffix(file, ".html") {
		return nil, fmt.Errorf("bad file")
	}
	return os.ReadFile(filepath.Join(r.dir, file))
}

// Compare builds a comparison report from the two most recent stored runs of
// one report definition. ok is false when fewer than two runs are stored.
func (r *Runner) Compare(id string) (d reportkit.Data, ok bool, err error) {
	if r.dir == "" || strings.ContainsAny(id, "/\\*?[") {
		return d, false, nil
	}
	prev, cur, ok, err := reportkit.RunStore{Dir: r.dir}.LastTwo(id)
	if err != nil || !ok {
		return d, false, err
	}
	return reportkit.Compare(prev, cur), true, nil
}
