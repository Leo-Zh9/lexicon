// Package metrics defines the API's Prometheus metrics.
package metrics

import (
	"context"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/Leo-Zh9/lexicon/internal/store"
)

var (
	HTTPDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "lexicon_http_request_duration_seconds", Help: "HTTP request latency by route.",
		Buckets: prometheus.ExponentialBuckets(0.001, 2.5, 12),
	}, []string{"route", "method", "code"})
	ImportDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "lexicon_import_duration_seconds", Help: "Localization file import duration.",
		Buckets: prometheus.ExponentialBuckets(0.01, 2, 12),
	}, []string{"role", "format"})
	ImportUnits = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "lexicon_import_units_total", Help: "Source units imported, by change kind.",
	}, []string{"kind"})
	ScheduledPairs = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "lexicon_schedule_pairs_total", Help: "String-locale pairs considered at scheduling, by outcome (job, exact_reuse, candidate_exists).",
	}, []string{"outcome"})
	JobResults = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "lexicon_job_results_total", Help: "Worker result submissions by outcome.",
	}, []string{"outcome"})
	Exports = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "lexicon_exports_total", Help: "Export requests by mode and result (built, blocked, error).",
	}, []string{"mode", "result"})
	ReviewDecisions = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "lexicon_review_decisions_total", Help: "Review decisions by decision and result.",
	}, []string{"decision", "result"})

	queueJobs       = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "lexicon_queue_jobs", Help: "Translation jobs by status."}, []string{"status"})
	queueOldest     = prometheus.NewGauge(prometheus.GaugeOpts{Name: "lexicon_queue_oldest_pending_seconds", Help: "Age of the oldest pending job."})
	attempts        = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "lexicon_job_attempts", Help: "Job attempts by outcome (cumulative, from the registry)."}, []string{"outcome"})
	outboxLagEvents = prometheus.NewGauge(prometheus.GaugeOpts{Name: "lexicon_tm_sync_lag_events", Help: "Outbox events not yet applied by the slowest index consumer."})
	outboxLagSecs   = prometheus.NewGauge(prometheus.GaugeOpts{Name: "lexicon_tm_sync_lag_seconds", Help: "Age of the oldest outbox event not yet applied."})
	validationRule  = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "lexicon_validation_errors", Help: "Blocking validation issues on live translations, by rule."}, []string{"rule"})
)

func Register(r prometheus.Registerer) {
	r.MustRegister(HTTPDuration, ImportDuration, ImportUnits, ScheduledPairs, JobResults, Exports, ReviewDecisions,
		queueJobs, queueOldest, attempts, outboxLagEvents, outboxLagSecs, validationRule)
}

// Sample refreshes registry gauges every interval until ctx ends.
func Sample(ctx context.Context, s *store.Store, every time.Duration, log *slog.Logger) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if g, err := s.Gauges(ctx); err != nil {
			log.Warn("sampling gauges", "err", err)
		} else {
			q := g.Queue
			for k, v := range map[string]int{"pending": q.Pending, "leased": q.Leased, "done": q.Done, "failed": q.Failed, "superseded": q.Superseded, "cancelled": q.Cancelled} {
				queueJobs.WithLabelValues(k).Set(float64(v))
			}
			queueOldest.Set(q.OldestPendingSecs)
			for k, v := range q.AttemptOutcomes {
				attempts.WithLabelValues(k).Set(float64(v))
			}
			outboxLagEvents.Set(float64(g.OutboxLagEvents))
			outboxLagSecs.Set(g.OutboxLagSeconds)
			validationRule.Reset()
			for k, v := range g.ValidationByRule {
				validationRule.WithLabelValues(k).Set(float64(v))
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
