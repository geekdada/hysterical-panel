package api

import (
	"database/sql"
	"math"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	nodeSpeedShortWindow = time.Hour
	nodeSpeedLongWindow  = 24 * time.Hour
	observationTimeFmt   = "2006-01-02 15:04:05.000Z"
)

// nodeSpeedStats holds rolling combined (tx + rx) speed metrics in bytes/sec
// derived from a Node's Observations. Nil fields mean no Observations exist in
// the corresponding window.
type nodeSpeedStats struct {
	PeakSpeed24h   *int64
	PeakSpeed1h    *int64
	AverageSpeed1h *int64
}

type nodeSpeedAggRow struct {
	Node         string        `db:"node"`
	PeakSpeed24h sql.NullInt64 `db:"peak_speed_24h"`
	PeakSpeed1h  sql.NullInt64 `db:"peak_speed_1h"`
	Bytes1h      int64         `db:"bytes_1h"`
	Elapsed1h    int64         `db:"elapsed_1h"`
}

func loadAllNodeSpeedStats(app core.App, now time.Time) (map[string]nodeSpeedStats, error) {
	return queryNodeSpeedStats(app, "", now)
}

func loadSingleNodeSpeedStats(app core.App, nodeID string, now time.Time) (nodeSpeedStats, error) {
	byNode, err := queryNodeSpeedStats(app, nodeID, now)
	if err != nil {
		return nodeSpeedStats{}, err
	}
	return byNode[nodeID], nil
}

func (h *Handlers) cachedAllNodeSpeedStats() (map[string]nodeSpeedStats, error) {
	if h.cache == nil {
		return loadAllNodeSpeedStats(h.app, h.cacheNow())
	}
	return h.cache.nodeSpeed.GetOrLoad("all", "all", func() (map[string]nodeSpeedStats, time.Duration, error) {
		stats, err := loadAllNodeSpeedStats(h.app, h.cacheNow())
		if err != nil {
			return nil, 0, err
		}
		return stats, cacheNodeSpeedStatsTTL, nil
	})
}

func (h *Handlers) cachedSingleNodeSpeedStats(nodeID string) (nodeSpeedStats, error) {
	if h.cache == nil {
		return loadSingleNodeSpeedStats(h.app, nodeID, h.cacheNow())
	}
	if all, ok := h.cache.nodeSpeed.Get("all"); ok {
		return all[nodeID], nil
	}
	key := "node:" + nodeID
	byNode, err := h.cache.nodeSpeed.GetOrLoad(key, key, func() (map[string]nodeSpeedStats, time.Duration, error) {
		stats, err := queryNodeSpeedStats(h.app, nodeID, h.cacheNow())
		if err != nil {
			return nil, 0, err
		}
		return stats, cacheNodeSpeedStatsTTL, nil
	})
	if err != nil {
		return nodeSpeedStats{}, err
	}
	return byNode[nodeID], nil
}

func queryNodeSpeedStats(app core.App, nodeID string, now time.Time) (map[string]nodeSpeedStats, error) {
	utcNow := now.UTC()
	params := dbx.Params{
		"cutoff24h": utcNow.Add(-nodeSpeedLongWindow).Format(observationTimeFmt),
		"cutoff1h":  utcNow.Add(-nodeSpeedShortWindow).Format(observationTimeFmt),
	}
	nodeFilter := ""
	if nodeID != "" {
		nodeFilter = "node = {:node} AND "
		params["node"] = nodeID
	}

	const speedExpr = "CAST(ROUND((CAST(tx_bytes AS REAL) + CAST(rx_bytes AS REAL)) / CAST(elapsed_seconds AS REAL)) AS INTEGER)"
	query := `
		SELECT
			node,
			MAX(` + speedExpr + `) AS peak_speed_24h,
			MAX(CASE WHEN observed_at >= {:cutoff1h} THEN ` + speedExpr + ` END) AS peak_speed_1h,
			SUM(CASE WHEN observed_at >= {:cutoff1h} THEN tx_bytes + rx_bytes ELSE 0 END) AS bytes_1h,
			SUM(CASE WHEN observed_at >= {:cutoff1h} THEN elapsed_seconds ELSE 0 END) AS elapsed_1h
		FROM monitor_observations
		WHERE ` + nodeFilter + `observed_at >= {:cutoff24h} AND elapsed_seconds > 0
		GROUP BY node
	`

	var rows []nodeSpeedAggRow
	if err := app.DB().NewQuery(query).Bind(params).All(&rows); err != nil {
		return nil, err
	}

	stats := make(map[string]nodeSpeedStats, len(rows))
	for _, row := range rows {
		stats[row.Node] = nodeSpeedStatsFromRow(row)
	}
	return stats, nil
}

func nodeSpeedStatsFromRow(row nodeSpeedAggRow) nodeSpeedStats {
	var out nodeSpeedStats
	if row.PeakSpeed24h.Valid {
		v := row.PeakSpeed24h.Int64
		out.PeakSpeed24h = &v
	}
	if row.PeakSpeed1h.Valid {
		v := row.PeakSpeed1h.Int64
		out.PeakSpeed1h = &v
	}
	if row.Elapsed1h > 0 {
		avg := int64(math.Round(float64(row.Bytes1h) / float64(row.Elapsed1h)))
		out.AverageSpeed1h = &avg
	}
	return out
}

func nullableInt64(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}
