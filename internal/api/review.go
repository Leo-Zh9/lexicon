package api

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Leo-Zh9/lexicon/internal/metrics"
	"github.com/Leo-Zh9/lexicon/internal/store"
)

// review answers DataTables' server-side protocol.
func (s *Server) review(c *gin.Context) {
	_, r, ok := s.release(c)
	if !ok {
		return
	}
	q := store.ReviewQuery{
		ReleaseID: r.ID, Locale: c.Query("locale"), Status: c.Query("status"), Validation: c.Query("validation"), Change: c.Query("change"),
		Search: c.Query("search[value]"),
	}
	q.Start, _ = strconv.Atoi(c.Query("start"))
	q.Length, _ = strconv.Atoi(c.DefaultQuery("length", "50"))
	if col := c.Query("order[0][column]"); col != "" {
		q.OrderCol = c.Query(fmt.Sprintf("columns[%s][data]", col))
		q.OrderDir = c.Query("order[0][dir]")
	}
	page, err := s.Store.Review(c.Request.Context(), q)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Server-Timing", fmt.Sprintf("db;dur=%.2f", page.QueryMs))
	draw, _ := strconv.Atoi(c.Query("draw"))
	c.JSON(200, gin.H{"draw": draw, "recordsTotal": page.Total, "recordsFiltered": page.Filtered, "data": page.Rows, "query_ms": page.QueryMs})
}

// reviewAll is the benchmark baseline: every row, filtered in the browser.
func (s *Server) reviewAll(c *gin.Context) {
	_, r, ok := s.release(c)
	if !ok {
		return
	}
	start := time.Now()
	rows, err := s.Store.ReviewAll(c.Request.Context(), r.ID, c.Query("locale"))
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Server-Timing", fmt.Sprintf("db;dur=%.2f", float64(time.Since(start).Microseconds())/1000))
	c.JSON(200, gin.H{"data": rows})
}

func (s *Server) reviewItem(c *gin.Context) {
	p, r, ok := s.release(c)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(c.Query("identity"), 10, 64)
	d, err := s.Store.Item(c.Request.Context(), p, r.ID, c.Query("locale"), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, d)
}

func (s *Server) edit(c *gin.Context) {
	p, ok := s.project(c)
	if !ok {
		return
	}
	var req store.EditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, fmt.Errorf("%w: %v", store.ErrInvalid, err))
		return
	}
	res, err := s.Store.Edit(c.Request.Context(), p, req, reviewer(c))
	if err != nil {
		fail(c, err)
		return
	}
	code := 200
	if !res.OK {
		code = 409
	}
	metrics.ReviewDecisions.WithLabelValues("edit", strconv.FormatBool(res.OK)).Inc()
	c.JSON(code, res)
}

func (s *Server) decide(c *gin.Context) {
	if _, ok := s.project(c); !ok {
		return
	}
	var body struct {
		Decision string               `json:"decision"`
		Items    []store.DecisionItem `json:"items"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, fmt.Errorf("%w: %v", store.ErrInvalid, err))
		return
	}
	if len(body.Items) == 0 || len(body.Items) > 500 {
		fail(c, fmt.Errorf("%w: between 1 and 500 items", store.ErrInvalid))
		return
	}
	res, err := s.Store.Decide(c.Request.Context(), body.Items, body.Decision, reviewer(c))
	if err != nil {
		fail(c, err)
		return
	}
	done := 0
	for _, r := range res {
		metrics.ReviewDecisions.WithLabelValues(body.Decision, strconv.FormatBool(r.OK)).Inc()
		if r.OK {
			done++
		}
	}
	c.JSON(200, gin.H{"applied": done, "results": res})
}
