package api

import (
	"sort"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// GET /nodes/:id/traffic/summary?from=&to=
// Node-wide traffic over a UTC datetime range, with a per-user breakdown sorted by total bytes.
func (h *Handlers) nodeTrafficSummary(e *core.RequestEvent) error {
	n, err := h.findActiveNode(e.Request.PathValue("id"))
	if err != nil {
		return err
	}
	from, to, r, rangeErr := requiredTrafficRange(e)
	if rangeErr != nil {
		return rangeErr
	}

	key := trafficCacheKey("node-summary", n.Id, from, to)
	body, err := h.cachedTraffic(key, func() (any, error) {
		rows, err := h.findTrafficRows("node = {:n}", map[string]any{"n": n.Id}, r)
		if err != nil {
			return nil, err
		}

		type userAgg struct{ tx, rx int64 }
		perUser := map[string]*userAgg{}
		var totalTx, totalRx int64
		for _, row := range rows {
			userID := row.GetString("user")
			a := perUser[userID]
			if a == nil {
				a = &userAgg{}
				perUser[userID] = a
			}
			tx := int64(row.GetInt("tx"))
			rx := int64(row.GetInt("rx"))
			a.tx += tx
			a.rx += rx
			totalTx += tx
			totalRx += rx
		}

		byUser := make([]map[string]any, 0, len(perUser))
		for userID, a := range perUser {
			email := userID
			if u, err := h.app.FindRecordById("users", userID); err == nil {
				email = u.GetString("email")
			}
			byUser = append(byUser, map[string]any{
				"user": map[string]any{"id": userID, "email": email},
				"tx":   a.tx,
				"rx":   a.rx,
			})
		}
		sort.Slice(byUser, func(i, j int) bool {
			return byUser[i]["tx"].(int64)+byUser[i]["rx"].(int64) > byUser[j]["tx"].(int64)+byUser[j]["rx"].(int64)
		})

		return map[string]any{
			"total":   map[string]any{"tx": totalTx, "rx": totalRx},
			"by_user": byUser,
		}, nil
	})
	if err != nil {
		return apis.NewBadRequestError("failed to read traffic", err)
	}
	return ok(e, body)
}

// GET /nodes/:id/traffic/series?granularity=hourly|daily&from=&to=
// from/to are UTC datetimes (same format as bucket in responses). Collapses the
// node's rows across all users into one point per bucket.
func (h *Handlers) nodeTrafficSeries(e *core.RequestEvent) error {
	n, err := h.findActiveNode(e.Request.PathValue("id"))
	if err != nil {
		return err
	}
	q := e.Request.URL.Query()
	gran := q.Get("granularity")
	if gran != "daily" {
		gran = "hourly"
	}

	r, rangeErr := optionalTrafficRange(e)
	if rangeErr != nil {
		return rangeErr
	}

	key := trafficCacheKey("node-series", n.Id, gran, q.Get("from"), q.Get("to"))
	body, err := h.cachedTraffic(key, func() (any, error) {
		rows, err := h.findTrafficRows("node = {:n}", map[string]any{"n": n.Id}, r)
		if err != nil {
			return nil, err
		}

		// collapse across users into one point per bucket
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
