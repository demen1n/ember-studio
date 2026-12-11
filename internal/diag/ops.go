package diag

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
)

// maxSamples bounds the durations kept per operation for percentiles.
const maxSamples = 10000

// Ops times operations: each one is logged when it ends, at Warn when it
// failed or took longer than its threshold, and counted for Summary. A nil
// *Ops does nothing.
type Ops struct {
	log  *slog.Logger
	slow func(op string) time.Duration

	mu    sync.Mutex
	stats map[string]*opStats
}

type opStats struct {
	count, failed, slow int
	samples             []time.Duration
}

// NewOps returns Ops that log to log. slow gives the threshold of an
// operation; nil means DefaultSlow.
func NewOps(log *slog.Logger, slow func(op string) time.Duration) *Ops {
	if slow == nil {
		slow = DefaultSlow
	}
	return &Ops{log: log, slow: slow, stats: map[string]*opStats{}}
}

// DefaultSlow is a second for most operations; what runs on every
// keystroke has 100 ms, what reads the whole schema has 5 s.
func DefaultSlow(op string) time.Duration {
	switch {
	case strings.HasPrefix(op, "complete."):
		return 100 * time.Millisecond
	case strings.HasPrefix(op, "meta.load"):
		return 5 * time.Second
	default:
		return time.Second
	}
}

// frequent operations run on every keystroke or mouse move, or by the
// thousand in a script: they are counted, but logged only when slow or
// failed.
func frequent(op string) bool {
	return strings.HasPrefix(op, "complete.") || op == "meta.schema" || op == "script.statement"
}

// Span is one running operation.
type Span struct {
	ops   *Ops
	op    string
	start time.Time
	attrs []any
}

// Start begins op; attrs go into its log record.
func (o *Ops) Start(op string, attrs ...any) *Span {
	return &Span{ops: o, op: op, start: time.Now(), attrs: attrs}
}

// Add appends attributes, e.g. what became known during the operation.
func (s *Span) Add(attrs ...any) {
	s.attrs = append(s.attrs, attrs...)
}

// End logs the operation and counts it. err may be nil; errAttr turns a
// non-nil err into log attributes (nil: the error text).
func (s *Span) End(err error, errAttr func(error) []any) {
	s.ops.Observe(s.op, time.Since(s.start), err, errAttr, s.attrs...)
}

// Observe logs and counts an operation timed elsewhere, like End.
func (o *Ops) Observe(op string, d time.Duration, err error, errAttr func(error) []any, attrs ...any) {
	if o == nil {
		return
	}
	slow := d > o.slow(op)
	o.record(op, d, err != nil, slow)

	level := slog.LevelDebug
	attrs = append([]any{slog.String("op", op), slog.Duration("took", d)}, attrs...)
	if slow {
		level = slog.LevelWarn
		attrs = append(attrs, slog.Bool("slow", true))
	}
	if level == slog.LevelDebug && err == nil && frequent(op) {
		return
	}
	if err != nil {
		level = slog.LevelWarn
		if errAttr != nil {
			attrs = append(attrs, errAttr(err)...)
		} else {
			attrs = append(attrs, slog.String("err", err.Error()))
		}
	}
	o.log.Log(context.Background(), level, "op", attrs...)
}

func (o *Ops) record(op string, d time.Duration, failed, slow bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	st := o.stats[op]
	if st == nil {
		st = &opStats{}
		o.stats[op] = st
	}
	st.count++
	if failed {
		st.failed++
	}
	if slow {
		st.slow++
	}
	if len(st.samples) < maxSamples {
		st.samples = append(st.samples, d)
	}
}

// OpSummary is the statistics of one operation.
type OpSummary struct {
	Op                  string
	Count, Failed, Slow int
	P50, P95, Max       time.Duration
}

// Summary returns the statistics of every operation so far, by name.
func (o *Ops) Summary() []OpSummary {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()

	out := make([]OpSummary, 0, len(o.stats))
	for op, st := range o.stats {
		s := slices.Clone(st.samples)
		slices.Sort(s)
		out = append(out, OpSummary{
			Op: op, Count: st.count, Failed: st.failed, Slow: st.slow,
			P50: percentile(s, 50), P95: percentile(s, 95), Max: percentile(s, 100),
		})
	}
	slices.SortFunc(out, func(a, b OpSummary) int { return strings.Compare(a.Op, b.Op) })
	return out
}

// LogSummary writes Summary to the log, one record per operation.
func (o *Ops) LogSummary() {
	for _, s := range o.Summary() {
		o.log.Info("summary", "op", s.Op, "count", s.Count, "failed", s.Failed, "slow", s.Slow,
			"p50", s.P50, "p95", s.P95, "max", s.Max)
	}
}

// percentile of sorted durations, nearest rank.
func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	i := (len(sorted)*p + 99) / 100
	return sorted[max(i-1, 0)]
}
