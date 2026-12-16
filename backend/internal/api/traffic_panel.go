package api

import (
	"sort"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func requiredTrafficRange(e *core.RequestEvent) (string, string, trafficRange, error) {
	q := e.Request.URL.Query()
	from := strings.TrimSpace(q.Get("from"))
	to := strings.TrimSpace(q.Get("to"))
	if from == "" || to == "" {
		return "", "", trafficRange{}, apis.NewBadRequestError("from and to are required", nil)
	}
	r, err := parseTrafficRange(from, to)
	return from, to, r, err
}

// optionalTrafficRange parses the optional from/to bounds of series endpoints.
func optionalTrafficRange(e *core.RequestEvent) (trafficRange, error) {
	q := e.Request.URL.Query()
	return parseTrafficRange(strings.TrimSpace(q.Get("from")), strings.TrimSpace(q.Get("to")))
}

// GET /traffic?from=&to=
// Admin dashboard global total over a UTC datetime range.
func (h *Handlers) panelTraffic(e *core.RequestEvent) error {
	from, to, r, rangeErr := requiredTrafficRange(e)
	if rangeErr != nil {
		return rangeErr
	}

	key := trafficCacheKey("panel", from, to)
	body, err := h.cachedTraffic(key, func() (any, error) {
		rows, err := h.findTrafficRows("", nil, r)
		if err != nil {
			return nil, err
		}

		var totalTx, totalRx int64
		for _, row := range rows {
			totalTx += int64(row.GetInt("tx"))
			totalRx += int64(row.GetInt("rx"))
		}

		return map[string]any{
			"from":  from,
			"to":    to,
			"total": map[string]any{"tx": totalTx, "rx": totalRx},
		}, nil
	})
	if err != nil {
		return apis.NewBadRequestError("failed to read traffic", err)
	}
	return ok(e, body)
}

// GET /traffic/series?granularity=hourly|daily&from=&to=
// Admin dashboard global time series. Reads the same rows as the range
// summaries and collapses them across every node and user, so totals stay
// aligned. Daily granularity groups rows into UTC day buckets. Days older than
// the hourly history appear as one point at UTC midnight in hourly series.
func (h *Handlers) panelTrafficSeries(e *core.RequestEvent) error {
	q := e.Request.URL.Query()
	gran := strings.TrimSpace(q.Get("granularity"))
	if gran != "daily" {
		gran = "hourly"
	}

	from, to, r, rangeErr := requiredTrafficRange(e)
	if rangeErr != nil {
		return rangeErr
	}

	key := trafficCacheKey("panel-series", gran, from, to)
	body, err := h.cachedTraffic(key, func() (any, error) {
		rows, err := h.findTrafficRows("", nil, r)
		if err != nil {
			return nil, err
		}

		type pt struct{ tx, rx int64 }
		buckets := map[string]*pt{}
		order := []string{}
		for _, row := range rows {
			b := row.GetString("bucket")
			if gran == "daily" {
				b = utcDailyBucketString(b)
			}
			p := buckets[b]
			if p == nil {
				p = &pt{}
				buckets[b] = p
				order = append(order, b)
			}
			p.tx += int64(row.GetInt("tx"))
			p.rx += int64(row.GetInt("rx"))
		}

		points := make([]map[string]any, 0, len(order))
		for _, b := range order {
			points = append(points, map[string]any{
				"bucket": b,
				"tx":     buckets[b].tx,
				"rx":     buckets[b].rx,
			})
		}

		return map[string]any{"granularity": gran, "points": points}, nil
	})
	if err != nil {
		return apis.NewBadRequestError("failed to read series", err)
	}
	return ok(e, body)
}

func utcDailyBucketString(bucket string) string {
	t, err := time.Parse("2006-01-02 15:04:05.000Z", bucket)
	if err != nil {
		return bucket
	}
	return utcDailyBucket(t)
}

// GET /nodes/traffic/summary?from=&to=
// Admin dashboard per-node total over a UTC datetime range.
func (h *Handlers) panelNodeTrafficSummary(e *core.RequestEvent) error {
	from, to, r, rangeErr := requiredTrafficRange(e)
	if rangeErr != nil {
		return rangeErr
	}

	key := trafficCacheKey("panel-nodes", from, to)
	body, err := h.cachedTraffic(key, func() (any, error) {
		rows, err := h.findTrafficRows("", nil, r)
		if err != nil {
			return nil, err
		}

		type nodeAgg struct{ tx, rx int64 }
		perNode := map[string]*nodeAgg{}
		var totalTx, totalRx int64
		for _, row := range rows {
			nodeID := row.GetString("node")
			a := perNode[nodeID]
			if a == nil {
				a = &nodeAgg{}
				perNode[nodeID] = a
			}
			tx := int64(row.GetInt("tx"))
			rx := int64(row.GetInt("rx"))
			a.tx += tx
			a.rx += rx
			totalTx += tx
			totalRx += rx
		}

		byNode := make([]map[string]any, 0, len(perNode))
		for nodeID, a := range perNode {
			byNode = append(byNode, map[string]any{
				"node": h.nodeRefByID(nodeID),
				"tx":   a.tx,
				"rx":   a.rx,
			})
		}
		sort.Slice(byNode, func(i, j int) bool {
			return byNode[i]["tx"].(int64)+byNode[i]["rx"].(int64) > byNode[j]["tx"].(int64)+byNode[j]["rx"].(int64)
		})

		return map[string]any{
			"from":    from,
			"to":      to,
			"total":   map[string]any{"tx": totalTx, "rx": totalRx},
			"by_node": byNode,
		}, nil
	})
	if err != nil {
		return apis.NewBadRequestError("failed to read node traffic", err)
	}
	return ok(e, body)
}
