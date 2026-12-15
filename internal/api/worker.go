package api

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Leo-Zh9/lexicon/internal/metrics"
	"github.com/Leo-Zh9/lexicon/internal/store"
)

func jobID(c *gin.Context) int64 {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	return id
}

func (s *Server) claim(c *gin.Context) {
	var b struct {
		Worker       string `json:"worker"`
		Limit        int    `json:"limit"`
		LeaseSeconds int    `json:"lease_seconds"`
	}
	if err := c.ShouldBindJSON(&b); err != nil || b.Worker == "" {
		fail(c, fmt.Errorf("%w: worker is required", store.ErrInvalid))
		return
	}
	lease := s.Lease
	if b.LeaseSeconds > 0 && b.LeaseSeconds <= 3600 {
		lease = time.Duration(b.LeaseSeconds) * time.Second
	}
	jobs, err := s.Store.Claim(c.Request.Context(), b.Worker, b.Limit, lease)
	if err != nil {
		fail(c, err)
		return
	}
	for _, j := range jobs {
		s.Log.Info("job claimed", "job", j.ID, "attempt", j.Attempt, "worker", b.Worker, "project", j.ProjectID, "locale", j.Locale)
	}
	c.JSON(200, gin.H{"jobs": jobs})
}

func (s *Server) heartbeat(c *gin.Context) {
	var b struct {
		Token        string `json:"token"`
		LeaseSeconds int    `json:"lease_seconds"`
	}
	c.ShouldBindJSON(&b)
	lease := s.Lease
	if b.LeaseSeconds > 0 && b.LeaseSeconds <= 3600 {
		lease = time.Duration(b.LeaseSeconds) * time.Second
	}
	if err := s.Store.Heartbeat(c.Request.Context(), jobID(c), b.Token, lease); err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func (s *Server) complete(c *gin.Context) {
	var b struct {
		Token string `json:"token"`
		store.JobResult
	}
	if err := c.ShouldBindJSON(&b); err != nil {
		fail(c, fmt.Errorf("%w: %v", store.ErrInvalid, err))
		return
	}
	res, err := s.Store.Complete(c.Request.Context(), jobID(c), b.Token, b.JobResult)
	if err != nil {
		outcome := "error"
		if errors.Is(err, store.ErrConflict) {
			outcome = "rejected"
		}
		metrics.JobResults.WithLabelValues(outcome).Inc()
		s.Log.Warn("job result refused", "job", jobID(c), "err", err.Error())
		fail(c, err)
		return
	}
	outcome := "stored"
	if res.Duplicate {
		outcome = "duplicate"
	}
	metrics.JobResults.WithLabelValues(outcome).Inc()
	s.Log.Info("job completed", "job", jobID(c), "translation", res.TranslationID, "duplicate", res.Duplicate, "issues", len(res.Issues))
	c.JSON(200, res)
}

func (s *Server) fail(c *gin.Context) {
	var b struct {
		Token string `json:"token"`
		Kind  string `json:"kind"`
		Error string `json:"error"`
	}
	if err := c.ShouldBindJSON(&b); err != nil {
		fail(c, fmt.Errorf("%w: %v", store.ErrInvalid, err))
		return
	}
	next, err := s.Store.Fail(c.Request.Context(), jobID(c), b.Token, b.Kind, b.Error)
	if err != nil {
		fail(c, err)
		return
	}
	metrics.JobResults.WithLabelValues("failed_" + b.Kind).Inc()
	s.Log.Warn("job attempt failed", "job", jobID(c), "kind", b.Kind, "next", next)
	c.JSON(200, gin.H{"status": next})
}

func (s *Server) outbox(c *gin.Context) {
	after, _ := strconv.ParseInt(c.Query("after"), 10, 64)
	limit, _ := strconv.Atoi(c.Query("limit"))
	evs, err := s.Store.Outbox(c.Request.Context(), after, limit)
	if err != nil {
		fail(c, err)
		return
	}
	if evs == nil {
		evs = []store.OutboxEvent{}
	}
	c.JSON(200, gin.H{"events": evs})
}

func (s *Server) ack(c *gin.Context) {
	var b struct {
		Consumer string `json:"consumer"`
		Last     int64  `json:"last_event_id"`
	}
	if err := c.ShouldBindJSON(&b); err != nil || b.Consumer == "" {
		fail(c, fmt.Errorf("%w: consumer is required", store.ErrInvalid))
		return
	}
	if err := s.Store.AckOutbox(c.Request.Context(), b.Consumer, b.Last); err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func (s *Server) approvedIndexable(c *gin.Context) {
	after, _ := strconv.ParseInt(c.Query("after"), 10, 64)
	limit, _ := strconv.Atoi(c.Query("limit"))
	evs, err := s.Store.ApprovedIndexable(c.Request.Context(), after, limit)
	if err != nil {
		fail(c, err)
		return
	}
	if evs == nil {
		evs = []store.OutboxEvent{}
	}
	c.JSON(200, gin.H{"entries": evs})
}

func (s *Server) verify(c *gin.Context) {
	var b struct {
		IDs []int64 `json:"ids"`
	}
	if err := c.ShouldBindJSON(&b); err != nil || len(b.IDs) > 1000 {
		fail(c, fmt.Errorf("%w: up to 1000 ids", store.ErrInvalid))
		return
	}
	ids, err := s.Store.StillApproved(c.Request.Context(), b.IDs)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, gin.H{"approved": ids})
}
