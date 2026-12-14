package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func TestNodeSpeedStatsRollingWindowsAndWeightedAverage(t *testing.T) {
	app := newMigratedTestApp(t)
	node := createOnlineTestNode(t, app, "tokyo", true, true, 0)
	now := time.Now().UTC().Truncate(time.Second)

	// Older than 24h: must be excluded from all windows.
	createSpeedTestObservation(t, app, node.Id, now.Add(-25*time.Hour), 10, 100000, 100000)
	// Between 1h and 24h: counts toward 24h peak only (2000 + 1000) / 10 = 300.
	createSpeedTestObservation(t, app, node.Id, now.Add(-3*time.Hour), 10, 2000, 1000)
	// Within 1h: (150 + 50) / 10 = 20 B/s and (900 + 300) / 30 = 40 B/s.
	// Weighted 1h average: (200 + 1200) / (10 + 30) = 1400 / 40 = 35 B/s.
	createSpeedTestObservation(t, app, node.Id, now.Add(-40*time.Minute), 10, 150, 50)
	createSpeedTestObservation(t, app, node.Id, now.Add(-10*time.Minute), 30, 900, 300)

	stats, err := loadSingleNodeSpeedStats(app, node.Id, now)
	if err != nil {
		t.Fatalf("loadSingleNodeSpeedStats: %v", err)
	}
	assertNullableInt64(t, "peak_speed_24h", stats.PeakSpeed24h, int64Ptr(300))
	assertNullableInt64(t, "peak_speed_1h", stats.PeakSpeed1h, int64Ptr(40))
	assertNullableInt64(t, "average_speed_1h", stats.AverageSpeed1h, int64Ptr(35))
}

func TestNodeSpeedStatsRoundingAndEmptyVsZero(t *testing.T) {
	app := newMigratedTestApp(t)
	emptyNode := createOnlineTestNode(t, app, "empty", true, false, 0)
	zeroNode := createOnlineTestNode(t, app, "zero", true, true, 0)
	oldOnlyNode := createOnlineTestNode(t, app, "old-only", true, true, 0)
	roundingNode := createOnlineTestNode(t, app, "rounding", true, true, 0)
	now := time.Now().UTC().Truncate(time.Second)

	// Zero-byte observation produces 0, not nil.
	createSpeedTestObservation(t, app, zeroNode.Id, now.Add(-5*time.Minute), 30, 0, 0)
	// Non-positive elapsed_seconds inserted directly into SQLite is ignored.
	_, err := app.DB().NewQuery(`
		INSERT INTO monitor_observations (id, node, observed_at, elapsed_seconds, tx_bytes, rx_bytes)
		VALUES ('corrupt_elapsed', {:node}, {:at}, 0, 5000, 5000)
	`).Bind(map[string]any{
		"node": emptyNode.Id,
		"at":   now.Add(-5 * time.Minute).Format(observationTimeFmt),
	}).Execute()
	if err != nil {
		t.Fatalf("insert zero-elapsed observation: %v", err)
	}
	// Observation older than 1h populates only 24h peak.
	createSpeedTestObservation(t, app, oldOnlyNode.Id, now.Add(-2*time.Hour), 10, 600, 400)
	// Halfway values round away from zero: 5 / 2 = 2.5 -> 3.
	createSpeedTestObservation(t, app, roundingNode.Id, now.Add(-5*time.Minute), 2, 3, 2)

	byNode, err := loadAllNodeSpeedStats(app, now)
	if err != nil {
		t.Fatalf("loadAllNodeSpeedStats: %v", err)
	}

	assertNullableInt64(t, "empty.peak_speed_24h", byNode[emptyNode.Id].PeakSpeed24h, nil)
	assertNullableInt64(t, "empty.peak_speed_1h", byNode[emptyNode.Id].PeakSpeed1h, nil)
	assertNullableInt64(t, "empty.average_speed_1h", byNode[emptyNode.Id].AverageSpeed1h, nil)

	assertNullableInt64(t, "zero.peak_speed_24h", byNode[zeroNode.Id].PeakSpeed24h, int64Ptr(0))
	assertNullableInt64(t, "zero.peak_speed_1h", byNode[zeroNode.Id].PeakSpeed1h, int64Ptr(0))
	assertNullableInt64(t, "zero.average_speed_1h", byNode[zeroNode.Id].AverageSpeed1h, int64Ptr(0))

	assertNullableInt64(t, "oldOnly.peak_speed_24h", byNode[oldOnlyNode.Id].PeakSpeed24h, int64Ptr(100))
	assertNullableInt64(t, "oldOnly.peak_speed_1h", byNode[oldOnlyNode.Id].PeakSpeed1h, nil)
	assertNullableInt64(t, "oldOnly.average_speed_1h", byNode[oldOnlyNode.Id].AverageSpeed1h, nil)

	assertNullableInt64(t, "rounding.peak_speed_24h", byNode[roundingNode.Id].PeakSpeed24h, int64Ptr(3))
	assertNullableInt64(t, "rounding.peak_speed_1h", byNode[roundingNode.Id].PeakSpeed1h, int64Ptr(3))
	assertNullableInt64(t, "rounding.average_speed_1h", byNode[roundingNode.Id].AverageSpeed1h, int64Ptr(3))
}

func TestNodeEndpointsReturnSpeedStatsAndPreserveHistoryWhenDisabled(t *testing.T) {
	app, h := newMgmtNodeTestHandlers(t)
	first := createOnlineTestNode(t, app, "first", true, true, 2)
	second := createOnlineTestNode(t, app, "second", true, false, 0)
	first.Set("current_tx_speed", 100)
	first.Set("current_rx_speed", 200)
	if err := app.Save(first); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	createSpeedTestObservation(t, app, first.Id, now.Add(-2*time.Hour), 10, 5000, 3000)    // 800 B/s
	createSpeedTestObservation(t, app, first.Id, now.Add(-10*time.Minute), 20, 1000, 3000) // 200 B/s

	var single Node
	callSpeedHandler(t, app, h.getNode, first.Id, &single)
	assertNullableInt64(t, "getNode.peak_speed_24h", single.PeakSpeed24h, int64Ptr(800))
	assertNullableInt64(t, "getNode.peak_speed_1h", single.PeakSpeed1h, int64Ptr(200))
	assertNullableInt64(t, "getNode.average_speed_1h", single.AverageSpeed1h, int64Ptr(200))

	var listed []Node
	callSpeedHandler(t, app, h.listNodes, "", &listed)
	byID := map[string]Node{}
	for _, n := range listed {
		byID[n.ID] = n
	}
	assertNullableInt64(t, "listNodes[first].peak_speed_24h", byID[first.Id].PeakSpeed24h, int64Ptr(800))
	assertNullableInt64(t, "listNodes[second].peak_speed_24h", byID[second.Id].PeakSpeed24h, nil)

	// Disabling zeroes Current Speed but keeps historical Peak/Average Speed.
	event, res := jsonRequestEvent(t, app, http.MethodPatch, "/api/panel/nodes/"+first.Id, map[string]any{"enabled": false})
	event.Request.SetPathValue("id", first.Id)
	if err := h.updateNode(event); err != nil {
		t.Fatalf("updateNode disable: %v", err)
	}
	var updated Node
	if err := json.Unmarshal(res.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updateNode response: %v", err)
	}
	if updated.CurrentTxSpeed != 0 || updated.CurrentRxSpeed != 0 {
		t.Fatalf("current speed after disable = %d/%d, want 0/0", updated.CurrentTxSpeed, updated.CurrentRxSpeed)
	}
	assertNullableInt64(t, "disabled.peak_speed_24h", updated.PeakSpeed24h, int64Ptr(800))
	assertNullableInt64(t, "disabled.peak_speed_1h", updated.PeakSpeed1h, int64Ptr(200))
	assertNullableInt64(t, "disabled.average_speed_1h", updated.AverageSpeed1h, int64Ptr(200))
}

func createSpeedTestObservation(t *testing.T, app core.App, nodeID string, observedAt time.Time, elapsed, tx, rx int64) {
	t.Helper()
	collection, err := app.FindCollectionByNameOrId("monitor_observations")
	if err != nil {
		t.Fatalf("find monitor_observations collection: %v", err)
	}
	record := core.NewRecord(collection)
	record.Set("node", nodeID)
	record.Set("observed_at", observedAt.UTC())
	record.Set("elapsed_seconds", elapsed)
	record.Set("tx_bytes", tx)
	record.Set("rx_bytes", rx)
	if err := app.Save(record); err != nil {
		t.Fatalf("save observation: %v", err)
	}
}

func assertNullableInt64(t *testing.T, name string, got, want *int64) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Fatalf("%s = %d, want nil", name, *got)
		}
		return
	}
	if got == nil {
		t.Fatalf("%s = nil, want %d", name, *want)
	}
	if *got != *want {
		t.Fatalf("%s = %d, want %d", name, *got, *want)
	}
}
