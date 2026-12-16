package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"hysterical-panel/internal/authstrings"
	"hysterical-panel/internal/token"
)

func newCachedTestHandlers(t *testing.T, clock func() time.Time) (core.App, *Handlers) {
	t.Helper()
	app := newMigratedTestApp(t)
	h := &Handlers{
		app:   app,
		cache: newPanelCacheWithClock(clock),
	}
	h.bindCacheInvalidation()
	return app, h
}

func TestNodeAuthCacheHitsAndSurgicalInvalidation(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	app, h := newCachedTestHandlers(t, func() time.Time { return now })

	userA := newUsersTestRecord(t, app, "cache-a@example.com", "SecretAlpha")
	userB := newUsersTestRecord(t, app, "cache-b@example.com", "SecretBeta")

	// First calls populate cache for both Hysteria and AnyTLS (case-insensitive hash).
	assertNodeAuthID(t, h, false, "SecretAlpha", userA.Id)
	assertNodeAuthID(t, h, true, strings.ToUpper(token.Sha256Hex("SecretAlpha")), userA.Id)
	assertNodeAuthID(t, h, false, "SecretBeta", userB.Id)

	// Confirm raw credential is never stored directly as a cache key.
	if _, ok := h.cache.nodeAuth.Get("hysteria-auth:SecretAlpha"); ok {
		t.Fatal("raw auth string must not be used directly as cache key")
	}
	keyA := "hysteria-auth:" + token.Sha256Hex("SecretAlpha")
	keyB := "hysteria-auth:" + token.Sha256Hex("SecretBeta")
	if _, ok := h.cache.nodeAuth.Get(keyA); !ok {
		t.Fatal("expected userA auth decision to be cached")
	}
	if _, ok := h.cache.nodeAuth.Get(keyB); !ok {
		t.Fatal("expected userB auth decision to be cached")
	}

	// Routine metadata write (last_connected_at) must keep userA's auth entry warm.
	freshA, err := app.FindRecordById("users", userA.Id)
	if err != nil {
		t.Fatal(err)
	}
	freshA.Set("last_connected_at", now)
	if err := app.Save(freshA); err != nil {
		t.Fatal(err)
	}
	if _, ok := h.cache.nodeAuth.Get(keyA); !ok {
		t.Fatal("routine last_connected_at update should not evict nodeAuth cache")
	}

	// Disabling userA evicts ONLY userA; userB remains cached.
	freshA.Set("status", "disabled")
	if err := app.Save(freshA); err != nil {
		t.Fatal(err)
	}
	if _, ok := h.cache.nodeAuth.Get(keyA); ok {
		t.Fatal("disabling userA should evict userA auth cache")
	}
	if _, ok := h.cache.nodeAuth.Get(keyB); !ok {
		t.Fatal("disabling userA should not evict userB auth cache")
	}
	assertNodeAuthRejected(t, nodeAuth(t, h, false, "SecretAlpha"), http.StatusForbidden)

	// Re-enabling userA immediately evicts the cached 403 decision.
	freshA.Set("status", "active")
	if err := app.Save(freshA); err != nil {
		t.Fatal(err)
	}
	assertNodeAuthID(t, h, false, "SecretAlpha", userA.Id)

	// Rotating auth string immediately rejects the retired secret and accepts the new one.
	if err := app.RunInTransaction(func(txApp core.App) error {
		_, err := authstrings.Rotate(txApp, userA.Id, "SecretAlpha2")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	assertNodeAuthRejected(t, nodeAuth(t, h, false, "SecretAlpha"), http.StatusUnauthorized)
	assertNodeAuthID(t, h, false, "SecretAlpha2", userA.Id)
}

func TestNodeAuthCacheCapsTTLAtSubscriptionExpiry(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	app, h := newCachedTestHandlers(t, func() time.Time { return now })

	user := newUsersTestRecord(t, app, "sub-expiry@example.com", "SubSecret")
	user.Set("subscription_required", true)
	if err := app.Save(user); err != nil {
		t.Fatal(err)
	}

	subTypeCol, err := app.FindCollectionByNameOrId("subscription_types")
	if err != nil {
		t.Fatal(err)
	}
	subType := core.NewRecord(subTypeCol)
	subType.Set("name", "Monthly")
	subType.Set("allowance_bytes", 1024*1024)
	subType.Set("reset_days", 30)
	if err := app.Save(subType); err != nil {
		t.Fatal(err)
	}

	// Grant ends in 3 seconds, shorter than the 15s default allowed TTL.
	grantCol, err := app.FindCollectionByNameOrId("user_subscriptions")
	if err != nil {
		t.Fatal(err)
	}
	endsAt := now.Add(3 * time.Second)
	startsAt := endsAt.Add(-360 * 24 * time.Hour)
	grant := core.NewRecord(grantCol)
	grant.Set("user", user.Id)
	grant.Set("subscription_type", subType.Id)
	grant.Set("starts_at", startsAt)
	grant.Set("ends_at", endsAt)
	grant.Set("window_index", 11)
	grant.Set("used_tx_bytes", 0)
	grant.Set("used_rx_bytes", 0)
	grant.Set("extra_bytes", 0)
	grant.Set("window_allowance_bytes", 1024*1024)
	if err := app.Save(grant); err != nil {
		t.Fatal(err)
	}

	assertNodeAuthID(t, h, false, "SubSecret", user.Id)

	// After 3 seconds, the grant expires; the cache entry must have expired too.
	now = now.Add(3 * time.Second)
	assertNodeAuthRejected(t, nodeAuth(t, h, false, "SubSecret"), http.StatusForbidden)
}

func TestTrafficAndDatabasePruneCacheInvalidation(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Hour)
	app, h := newCachedTestHandlers(t, func() time.Time { return now })

	user := newUsersTestRecord(t, app, "traffic-cache@example.com", "TrafficSecret")
	node := createOnlineTestNode(t, app, "alpha-node", true, true, 1)

	hourlyCol, err := app.FindCollectionByNameOrId(trafficHourlyTable)
	if err != nil {
		t.Fatal(err)
	}
	dailyCol, err := app.FindCollectionByNameOrId(trafficDailyTable)
	if err != nil {
		t.Fatal(err)
	}
	bucketHour := now.Add(-time.Hour)
	bucketDay := bucketHour.Truncate(24 * time.Hour)

	hourlyRec := core.NewRecord(hourlyCol)
	hourlyRec.Set("user", user.Id)
	hourlyRec.Set("node", node.Id)
	hourlyRec.Set("bucket", bucketHour)
	hourlyRec.Set("tx", 100)
	hourlyRec.Set("rx", 200)
	if err := app.Save(hourlyRec); err != nil {
		t.Fatal(err)
	}
	dailyRec := core.NewRecord(dailyCol)
	dailyRec.Set("user", user.Id)
	dailyRec.Set("node", node.Id)
	dailyRec.Set("bucket", bucketDay)
	dailyRec.Set("tx", 100)
	dailyRec.Set("rx", 200)
	if err := app.Save(dailyRec); err != nil {
		t.Fatal(err)
	}

	fromStr := bucketDay.Format(types.DefaultDateLayout)
	toStr := now.Add(time.Hour).Format(types.DefaultDateLayout)
	query := "?" + url.Values{"from": {fromStr}, "to": {toStr}}.Encode()

	callPanelTraffic := func() (int64, int64) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/panel/traffic"+query, nil)
		ev := &core.RequestEvent{App: app}
		ev.Request = req
		ev.Response = rec
		if err := h.panelTraffic(ev); err != nil {
			t.Fatalf("panelTraffic: %v", err)
		}
		var body struct {
			Total struct {
				Tx int64 `json:"tx"`
				Rx int64 `json:"rx"`
			} `json:"total"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Total.Tx, body.Total.Rx
	}

	tx, rx := callPanelTraffic()
	if tx != 100 || rx != 200 {
		t.Fatalf("initial panelTraffic = (%d, %d), want (100, 200)", tx, rx)
	}
	if h.cache.traffic.Len() != 1 || h.cache.hourlyBoundary.Len() != 1 {
		t.Fatalf("expected traffic and hourlyBoundary caches populated, got %d / %d", h.cache.traffic.Len(), h.cache.hourlyBoundary.Len())
	}

	// Routine node telemetry update must NOT evict traffic cache.
	node.Set("current_tx_speed", 999)
	if err := app.Save(node); err != nil {
		t.Fatal(err)
	}
	if h.cache.traffic.Len() != 1 {
		t.Fatal("routine node telemetry update should not clear traffic cache")
	}

	// Updating traffic_hourly invalidates traffic cache immediately.
	hourlyRec.Set("tx", 400)
	if err := app.Save(hourlyRec); err != nil {
		t.Fatal(err)
	}
	if h.cache.traffic.Len() != 0 {
		t.Fatal("traffic_hourly update should clear traffic cache")
	}
	tx, rx = callPanelTraffic()
	if tx != 400 || rx != 200 {
		t.Fatalf("updated panelTraffic = (%d, %d), want (400, 200)", tx, rx)
	}

	// Renaming a node invalidates traffic cache (nodeRefByID name changes).
	node.Set("name", "renamed-node")
	if err := app.Save(node); err != nil {
		t.Fatal(err)
	}
	if h.cache.traffic.Len() != 0 {
		t.Fatal("node rename should clear traffic cache")
	}

	// Re-populate caches, then run pruneDatabaseTraffic (raw SQL) and ensure all 3 caches clear.
	_, _ = callPanelTraffic()
	rec := httptest.NewRecorder()
	ev := &core.RequestEvent{App: app}
	ev.Request = httptest.NewRequest(http.MethodGet, "/api/panel/database/stats", nil)
	ev.Response = rec
	if err := h.databaseStats(ev); err != nil {
		t.Fatalf("databaseStats: %v", err)
	}
	if h.cache.databaseStats.Len() != 1 {
		t.Fatal("expected databaseStats cache populated")
	}

	pruneRec := httptest.NewRecorder()
	pruneEv := &core.RequestEvent{App: app}
	pruneEv.Request = httptest.NewRequest(http.MethodPost, "/api/panel/database/prune", nil)
	pruneEv.Response = pruneRec
	if err := h.pruneDatabaseTraffic(pruneEv); err != nil {
		t.Fatalf("pruneDatabaseTraffic: %v", err)
	}
	if h.cache.traffic.Len() != 0 || h.cache.hourlyBoundary.Len() != 0 || h.cache.databaseStats.Len() != 0 {
		t.Fatal("pruneDatabaseTraffic should invalidate traffic, hourlyBoundary, and databaseStats caches")
	}
}

func TestNodeSpeedStatsCacheAndInvalidation(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	app, h := newCachedTestHandlers(t, func() time.Time { return now })

	node := createOnlineTestNode(t, app, "speed-node", true, true, 1)
	createSpeedTestObservation(t, app, node.Id, now.Add(-10*time.Minute), 10, 1000, 1000) // 200 B/s

	all, err := h.cachedAllNodeSpeedStats()
	if err != nil {
		t.Fatal(err)
	}
	assertNullableInt64(t, "initial peak_speed_1h", all[node.Id].PeakSpeed1h, int64Ptr(200))
	if h.cache.nodeSpeed.Len() != 1 {
		t.Fatalf("expected 1 cached entry, got %d", h.cache.nodeSpeed.Len())
	}

	// Single-node lookup reuses "all" cache without adding a second entry.
	single, err := h.cachedSingleNodeSpeedStats(node.Id)
	if err != nil {
		t.Fatal(err)
	}
	assertNullableInt64(t, "single peak_speed_1h", single.PeakSpeed1h, int64Ptr(200))
	if h.cache.nodeSpeed.Len() != 1 {
		t.Fatalf("single lookup should reuse all cache, got %d entries", h.cache.nodeSpeed.Len())
	}

	// New observation invalidates cache immediately.
	createSpeedTestObservation(t, app, node.Id, now.Add(-1*time.Minute), 10, 4000, 1000) // 500 B/s
	if h.cache.nodeSpeed.Len() != 0 {
		t.Fatal("new monitor_observation should invalidate nodeSpeed cache")
	}
	single, err = h.cachedSingleNodeSpeedStats(node.Id)
	if err != nil {
		t.Fatal(err)
	}
	assertNullableInt64(t, "updated peak_speed_1h", single.PeakSpeed1h, int64Ptr(500))
}

func TestSettingsIgnoredIPsStatsAndSharedReadCaches(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	app, h := newCachedTestHandlers(t, func() time.Time { return now })

	// 1. Settings cache + pinOIDCIssuer raw SQL invalidation.
	s := h.loadSettings()
	if s.OpenRegistration {
		t.Fatal("expected open_registration false initially")
	}
	if h.cache.settings.Len() != 1 {
		t.Fatal("expected settings cache populated")
	}
	rec, err := h.settingsRecord()
	if err != nil {
		t.Fatal(err)
	}
	rec.Set("open_registration", true)
	rec.Set("oidc_enabled", true)
	if err := app.Save(rec); err != nil {
		t.Fatal(err)
	}
	if !h.loadSettings().OpenRegistration {
		t.Fatal("expected settings cache invalidated after app_settings save")
	}
	if err := h.pinOIDCIssuer(rec, "https://panel.example.com/api/oidc"); err != nil {
		t.Fatal(err)
	}
	if got := h.loadSettings().OIDCIssuer; got != "https://panel.example.com/api/oidc" {
		t.Fatalf("OIDCIssuer after pin = %q, want https://panel.example.com/api/oidc", got)
	}

	// 2. Ignored connection IPs cache.
	if h.isConnectionIPIgnored("203.0.113.10") {
		t.Fatal("expected IP not ignored initially")
	}
	if h.cache.ignoredIPs.Len() != 1 {
		t.Fatal("expected ignoredIPs cache populated")
	}
	ignoredCol, err := app.FindCollectionByNameOrId("ignored_connection_ips")
	if err != nil {
		t.Fatal(err)
	}
	ignoredRec := core.NewRecord(ignoredCol)
	ignoredRec.Set("ip", "203.0.113.10")
	if err := app.Save(ignoredRec); err != nil {
		t.Fatal(err)
	}
	if !h.isConnectionIPIgnored("203.0.113.10") {
		t.Fatal("expected ignoredIPs cache invalidated after insert")
	}

	// 3. UserStats cache ignores metadata updates, invalidates on create & status change.
	u := newUsersTestRecord(t, app, "stats-user@example.com", "StatsSecret")
	getStats := func() UserStatsResponse {
		t.Helper()
		w := httptest.NewRecorder()
		ev := &core.RequestEvent{App: app}
		ev.Request = httptest.NewRequest(http.MethodGet, "/api/panel/users/stats", nil)
		ev.Response = w
		if err := h.getUserStats(ev); err != nil {
			t.Fatal(err)
		}
		var out UserStatsResponse
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	st := getStats()
	if st.Total != 1 || st.Active != 1 {
		t.Fatalf("initial stats = %+v, want {Total:1 Active:1}", st)
	}
	u.Set("last_connected_at", now)
	if err := app.Save(u); err != nil {
		t.Fatal(err)
	}
	if h.cache.userStats.Len() != 1 {
		t.Fatal("routine last_connected_at write should not invalidate userStats")
	}
	u.Set("status", "disabled")
	if err := app.Save(u); err != nil {
		t.Fatal(err)
	}
	st = getStats()
	if st.Total != 1 || st.Active != 0 {
		t.Fatalf("stats after disable = %+v, want {Total:1 Active:0}", st)
	}

	// 4. Current auth string batch cache + invalidation on rotation.
	m, err := h.currentAuthStrings([]string{u.Id})
	if err != nil || m[u.Id] != "StatsSecret" {
		t.Fatalf("currentAuthStrings = (%v, %v), want StatsSecret", m, err)
	}
	if h.cache.currentAuth.Len() != 1 {
		t.Fatal("expected currentAuth cache populated")
	}
	if err := app.RunInTransaction(func(txApp core.App) error {
		_, err := authstrings.Rotate(txApp, u.Id, "StatsSecret2")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	m, err = h.currentAuthStrings([]string{u.Id})
	if err != nil || m[u.Id] != "StatsSecret2" {
		t.Fatalf("currentAuthStrings after rotate = (%v, %v), want StatsSecret2", m, err)
	}
}

func TestNodeAuthPostInvalidationDoesNotJoinStaleInFlightLoad(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	app, h := newCachedTestHandlers(t, func() time.Time { return now })

	u := newUsersTestRecord(t, app, "race-auth@example.com", "RaceSecret")

	loaded := make(chan struct{})
	release := make(chan struct{})
	firstDone := make(chan struct{})

	go func() {
		defer close(firstDone)
		decision, err := h.resolveNodeClientAuth("hysteria-auth", "RaceSecret", func(raw string) (*core.Record, error) {
			rec, err := authstrings.FindCurrentUserByAuthString(app, raw)
			close(loaded)
			<-release
			return rec, err
		})
		if err != nil || !decision.Allowed {
			t.Errorf("pre-disable in-flight auth got (%+v, %v), want Allowed=true", decision, err)
		}
	}()

	<-loaded

	// Disable the user while the pre-invalidation auth load is still in flight.
	fresh, err := app.FindRecordById("users", u.Id)
	if err != nil {
		t.Fatal(err)
	}
	fresh.Set("status", "disabled")
	if err := app.Save(fresh); err != nil {
		t.Fatal(err)
	}

	// A new auth request arriving after the disable must not join the stale
	// singleflight call and must be rejected immediately.
	assertNodeAuthRejected(t, nodeAuth(t, h, false, "RaceSecret"), http.StatusForbidden)

	close(release)
	<-firstDone

	// The completed stale load must also not overwrite the fresh 403 decision.
	assertNodeAuthRejected(t, nodeAuth(t, h, false, "RaceSecret"), http.StatusForbidden)
}

func TestCurrentAuthStringsBatchGuardAgainstConcurrentRotation(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	app, h := newCachedTestHandlers(t, func() time.Time { return now })

	u := newUsersTestRecord(t, app, "race-batch@example.com", "OldBatchSecret")

	// Simulate a batch read fetching the old credential right before a
	// concurrent rotation commits and triggers the invalidation hook.
	got, err := h.currentAuthStringsWithFetch([]string{u.Id}, func(missing []string) (map[string]string, error) {
		fetched, err := authstrings.CurrentByUserIDs(app, missing)
		if err != nil {
			return nil, err
		}
		if err := app.RunInTransaction(func(txApp core.App) error {
			_, err := authstrings.Rotate(txApp, u.Id, "NewBatchSecret")
			return err
		}); err != nil {
			return nil, err
		}
		return fetched, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got[u.Id] != "OldBatchSecret" {
		t.Fatalf("in-flight batch return = %q, want OldBatchSecret", got[u.Id])
	}

	// The stale batch load must NOT poison currentAuth with the retired secret.
	if cached, ok := h.cache.currentAuth.Get(u.Id); ok {
		t.Fatalf("currentAuth cache poisoned with %q after concurrent rotation", cached)
	}

	// Subsequent user detail / management API lookups must see the rotated secret.
	current, err := h.currentAuthString(u.Id)
	if err != nil || current != "NewBatchSecret" {
		t.Fatalf("currentAuthString after rotation = (%q, %v), want (NewBatchSecret, nil)", current, err)
	}
}
