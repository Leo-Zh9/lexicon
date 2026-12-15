// Package api is the HTTP layer over the store.
package api

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/Leo-Zh9/lexicon/internal/db"
	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/metrics"
	"github.com/Leo-Zh9/lexicon/internal/store"
)

type Server struct {
	Store       *store.Store
	DB          *sql.DB
	Log         *slog.Logger
	WorkerToken string
	WebDir      string
	Lease       time.Duration
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), s.observe())
	r.MaxMultipartMemory = l10n.MaxFileBytes

	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/readyz", s.ready)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	a := r.Group("/api", sameOrigin)
	a.GET("/projects", s.listProjects)
	a.POST("/projects", s.createProject)
	a.GET("/projects/:project", s.getProject)
	a.GET("/projects/:project/releases", s.listReleases)
	a.POST("/projects/:project/releases", s.createRelease)
	a.POST("/projects/:project/releases/:release/files", s.importFile)
	a.POST("/projects/:project/releases/:release/schedule", s.schedule)
	a.GET("/projects/:project/releases/:release/stats", s.stats)
	a.GET("/projects/:project/releases/:release/validation", s.validation)
	a.GET("/projects/:project/releases/:release/export", s.export)
	a.GET("/projects/:project/releases/:release/artifacts", s.artifacts)
	a.GET("/projects/:project/glossary", s.getGlossary)
	a.POST("/projects/:project/glossary", s.addGlossary)
	a.GET("/projects/:project/releases/:release/review", s.review)
	a.GET("/projects/:project/releases/:release/review/all", s.reviewAll)
	a.GET("/projects/:project/releases/:release/review/item", s.reviewItem)
	a.POST("/projects/:project/review/edit", s.edit)
	a.POST("/projects/:project/review/decide", s.decide)

	in := r.Group("/internal", s.workerAuth)
	in.POST("/jobs/claim", s.claim)
	in.POST("/jobs/:id/heartbeat", s.heartbeat)
	in.POST("/jobs/:id/result", s.complete)
	in.POST("/jobs/:id/fail", s.fail)
	in.GET("/outbox", s.outbox)
	in.POST("/outbox/ack", s.ack)
	in.GET("/tm/approved", s.approvedIndexable)
	in.POST("/tm/verify", s.verify)

	if s.WebDir != "" {
		r.Static("/static", s.WebDir)
		r.StaticFile("/", s.WebDir+"/index.html")
		r.StaticFile("/review", s.WebDir+"/review.html")
	}
	return r
}

// observe records latency by route and writes one structured log line per
// request. Bodies and headers are not logged.
func (s *Server) observe() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		d := time.Since(start)
		metrics.HTTPDuration.WithLabelValues(route, c.Request.Method, strconv.Itoa(c.Writer.Status())).Observe(d.Seconds())
		if route == "/metrics" || route == "/healthz" || route == "/static/*filepath" {
			return
		}
		attrs := []any{"method", c.Request.Method, "route", route, "status", c.Writer.Status(), "duration_ms", float64(d.Microseconds()) / 1000}
		for _, k := range []string{"project", "release", "id"} {
			if v := c.Param(k); v != "" {
				attrs = append(attrs, k, v)
			}
		}
		if len(c.Errors) > 0 {
			attrs = append(attrs, "error", c.Errors.String())
		}
		s.Log.Info("request", attrs...)
	}
}

func (s *Server) ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := s.DB.PingContext(ctx); err != nil {
		c.JSON(503, gin.H{"status": "unavailable", "mysql": err.Error()})
		return
	}
	pending, err := db.PendingMySQL(ctx, s.DB)
	if err != nil || len(pending) > 0 {
		c.JSON(503, gin.H{"status": "unavailable", "pending_migrations": pending, "error": fmt.Sprint(err)})
		return
	}
	c.JSON(200, gin.H{"status": "ready", "mysql": "ok"})
}

// sameOrigin refuses state-changing requests a browser sends from another
// site. The API has no login, so without this any page the reviewer opens
// could post approvals to it. Browsers always send Origin on cross-site
// POSTs; command-line clients send none.
func sameOrigin(c *gin.Context) {
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
		c.Next()
		return
	}
	if o := c.GetHeader("Origin"); o != "" {
		u, err := url.Parse(o)
		if err != nil || u.Host != c.Request.Host {
			c.AbortWithStatusJSON(403, gin.H{"error": "cross-origin request refused"})
			return
		}
	}
	c.Next()
}

func (s *Server) workerAuth(c *gin.Context) {
	got := c.GetHeader("X-Worker-Token")
	if s.WorkerToken == "" || subtle.ConstantTimeCompare([]byte(got), []byte(s.WorkerToken)) != 1 {
		c.AbortWithStatusJSON(401, gin.H{"error": "worker token required"})
		return
	}
	c.Next()
}

func fail(c *gin.Context, err error) {
	code := 500
	switch {
	case errors.Is(err, store.ErrNotFound):
		code = 404
	case errors.Is(err, store.ErrConflict):
		code = 409
	case errors.Is(err, store.ErrInvalid):
		code = 400
	}
	c.Error(err)
	msg := err.Error()
	if code == 500 {
		msg = "internal error"
	}
	c.AbortWithStatusJSON(code, gin.H{"error": msg})
}

func (s *Server) project(c *gin.Context) (*store.Project, bool) {
	p, err := s.Store.Project(c.Request.Context(), c.Param("project"))
	if err != nil {
		fail(c, err)
		return nil, false
	}
	return p, true
}

func (s *Server) release(c *gin.Context) (*store.Project, *store.Release, bool) {
	p, ok := s.project(c)
	if !ok {
		return nil, nil, false
	}
	r, err := s.Store.Release(c.Request.Context(), p.ID, c.Param("release"))
	if err != nil {
		fail(c, err)
		return nil, nil, false
	}
	return p, r, true
}

func (s *Server) listProjects(c *gin.Context) {
	ps, err := s.Store.Projects(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, ps)
}

func (s *Server) createProject(c *gin.Context) {
	var p store.Project
	if err := c.ShouldBindJSON(&p); err != nil {
		fail(c, fmt.Errorf("%w: %v", store.ErrInvalid, err))
		return
	}
	out, err := s.Store.CreateProject(c.Request.Context(), p)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, out)
}

func (s *Server) getProject(c *gin.Context) {
	if p, ok := s.project(c); ok {
		c.JSON(200, p)
	}
}

func (s *Server) listReleases(c *gin.Context) {
	p, ok := s.project(c)
	if !ok {
		return
	}
	rs, err := s.Store.Releases(c.Request.Context(), p.ID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, rs)
}

func (s *Server) createRelease(c *gin.Context) {
	p, ok := s.project(c)
	if !ok {
		return
	}
	var body struct {
		Name    string `json:"name"`
		Holdout bool   `json:"holdout"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, fmt.Errorf("%w: %v", store.ErrInvalid, err))
		return
	}
	r, err := s.Store.CreateRelease(c.Request.Context(), p.ID, body.Name, body.Holdout)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, r)
}

// importFile takes the file as a multipart field "file" or as the raw body.
func (s *Server) importFile(c *gin.Context) {
	p, r, ok := s.release(c)
	if !ok {
		return
	}
	var data []byte
	var err error
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, l10n.MaxFileBytes+1<<20)
	if strings.HasPrefix(c.ContentType(), "multipart/") {
		fh, ferr := c.FormFile("file")
		if ferr != nil {
			fail(c, fmt.Errorf("%w: multipart upload needs a \"file\" field", store.ErrInvalid))
			return
		}
		if fh.Size > l10n.MaxFileBytes {
			fail(c, fmt.Errorf("%w: file exceeds %d bytes", store.ErrInvalid, l10n.MaxFileBytes))
			return
		}
		f, err := fh.Open()
		if err != nil {
			fail(c, err)
			return
		}
		data, err = io.ReadAll(io.LimitReader(f, l10n.MaxFileBytes+1))
		f.Close()
	} else {
		data, err = io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, l10n.MaxFileBytes))
	}
	if err != nil {
		fail(c, fmt.Errorf("%w: %v", store.ErrInvalid, err))
		return
	}
	opt := store.ImportOptions{
		Resource: c.Query("resource"), Locale: c.Query("locale"), Role: c.Query("role"),
		Strategy: c.Query("strategy"), Schedule: c.DefaultQuery("schedule", "true") == "true",
	}
	rep, err := s.Store.Import(c.Request.Context(), p, r, data, opt)
	if err != nil {
		fail(c, err)
		return
	}
	if !rep.Skipped {
		metrics.ImportDuration.WithLabelValues(rep.Role, rep.Format).Observe(rep.DurationMs / 1000)
		metrics.ImportUnits.WithLabelValues("added").Add(float64(rep.Added))
		metrics.ImportUnits.WithLabelValues("modified").Add(float64(rep.Modified))
		metrics.ImportUnits.WithLabelValues("unchanged").Add(float64(rep.Unchanged))
		if sr := rep.Schedule; sr != nil {
			metrics.ScheduledPairs.WithLabelValues("job").Add(float64(sr.JobsScheduled))
			metrics.ScheduledPairs.WithLabelValues("exact_reuse").Add(float64(sr.ExactReuse))
			metrics.ScheduledPairs.WithLabelValues("candidate_exists").Add(float64(sr.CandidateExists))
		}
	}
	s.Log.Info("import", "project", p.Slug, "release", r.Name, "resource", rep.Resource, "locale", rep.Locale, "role", rep.Role,
		"skipped", rep.Skipped, "units", rep.Units, "writes", rep.WritesTotal, "duration_ms", rep.DurationMs)
	c.JSON(200, rep)
}

func (s *Server) schedule(c *gin.Context) {
	p, r, ok := s.release(c)
	if !ok {
		return
	}
	sr, err := s.Store.Schedule(c.Request.Context(), p, r, c.DefaultQuery("strategy", store.StrategyIncremental))
	if err != nil {
		fail(c, err)
		return
	}
	metrics.ScheduledPairs.WithLabelValues("job").Add(float64(sr.JobsScheduled))
	metrics.ScheduledPairs.WithLabelValues("exact_reuse").Add(float64(sr.ExactReuse))
	c.JSON(200, sr)
}

func (s *Server) stats(c *gin.Context) {
	p, r, ok := s.release(c)
	if !ok {
		return
	}
	st, err := s.Store.ReleaseStats(c.Request.Context(), p, r)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, st)
}

func (s *Server) validation(c *gin.Context) {
	p, r, ok := s.release(c)
	if !ok {
		return
	}
	rep, _, err := s.Store.Export(c.Request.Context(), p, r, c.Query("resource"), c.Query("locale"), "release", true)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, rep)
}

// export returns the file when it can be built; a blocked release export
// returns 422 with the validation report.
func (s *Server) export(c *gin.Context) {
	p, r, ok := s.release(c)
	if !ok {
		return
	}
	mode := c.DefaultQuery("mode", "release")
	rep, out, err := s.Store.Export(c.Request.Context(), p, r, c.Query("resource"), c.Query("locale"), mode, false)
	if err != nil {
		metrics.Exports.WithLabelValues(mode, "error").Inc()
		fail(c, err)
		return
	}
	if out == nil {
		metrics.Exports.WithLabelValues(mode, "blocked").Inc()
		c.JSON(422, rep)
		return
	}
	metrics.Exports.WithLabelValues(mode, "built").Inc()
	if c.Query("report") == "1" {
		c.JSON(200, rep)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+rep.Artifact.Filename+`"`)
	c.Header("X-Artifact-SHA256", rep.Artifact.SHA256)
	c.Data(200, "application/xml; charset=utf-8", out)
}

func (s *Server) artifacts(c *gin.Context) {
	_, r, ok := s.release(c)
	if !ok {
		return
	}
	a, err := s.Store.Artifacts(c.Request.Context(), r.ID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, a)
}

func (s *Server) getGlossary(c *gin.Context) {
	p, ok := s.project(c)
	if !ok {
		return
	}
	g, err := s.Store.Glossary(c.Request.Context(), p.ID, c.Query("locale"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, g)
}

func (s *Server) addGlossary(c *gin.Context) {
	p, ok := s.project(c)
	if !ok {
		return
	}
	var b struct {
		Locale string `json:"locale"`
		Source string `json:"source"`
		Target string `json:"target"`
		Note   string `json:"note"`
	}
	if err := c.ShouldBindJSON(&b); err != nil {
		fail(c, fmt.Errorf("%w: %v", store.ErrInvalid, err))
		return
	}
	if err := s.Store.AddGlossaryTerm(c.Request.Context(), p.ID, b.Locale, b.Source, b.Target, b.Note); err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, b)
}

func reviewer(c *gin.Context) string {
	if r := c.GetHeader("X-Reviewer"); r != "" && len(r) <= 64 {
		return r
	}
	return "reviewer"
}
