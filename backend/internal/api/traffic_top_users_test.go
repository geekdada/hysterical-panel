package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func createHourlyTraffic(t *testing.T, app core.App, userID, nodeID string, hour time.Time, tx, rx int64) {
	t.Helper()
	collection, err := app.FindCollectionByNameOrId(trafficHourlyTable)
	if err != nil {
		t.Fatal(err)
	}
	row := core.NewRecord(collection)
	row.Set("user", userID)
	row.Set("node", nodeID)
	row.Set("bucket", hour)
	row.Set("tx", tx)
	row.Set("rx", rx)
	if err := app.Save(row); err != nil {
		t.Fatal(err)
	}
}

func topUsersPath(sort string) string {
	query := url.Values{
		"from": {formatBucket(trafficDay1)},
		"to":   {formatBucket(trafficDay1.Add(24*time.Hour - time.Second))},
	}
	if sort != "" {
		query.Set("sort", sort)
	}
	return "/api/panel/users/traffic/summary?" + query.Encode()
}

func TestTopUserTrafficRanksAllUsersBySelectedColumn(t *testing.T) {
	app := newMigratedTestApp(t)
	admin := newUsersTestRecord(t, app, "admin@example.com", "admin-auth")
	admin.Set("role", "admin")
	if err := app.Save(admin); err != nil {
		t.Fatal(err)
	}
	token, err := admin.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	first := createOnlineTestNode(t, app, "first", true, true, 0)
	second := createOnlineTestNode(t, app, "second", true, true, 0)

	// u1..u12 have rising totals made of rx. The tx user ranks last by total.
	for i := int64(1); i <= 12; i++ {
		user := newUsersTestRecord(t, app, fmt.Sprintf("u%d@example.com", i), fmt.Sprintf("auth-%d", i))
		createHourlyTraffic(t, app, user.Id, first.Id, trafficDay1.Add(time.Hour), 0, 100*i)
		createHourlyTraffic(t, app, user.Id, second.Id, trafficDay1.Add(2*time.Hour), 0, 100*i)
	}
	uploader := newUsersTestRecord(t, app, "uploader@example.com", "uploader-auth")
	createHourlyTraffic(t, app, uploader.Id, first.Id, trafficDay1.Add(time.Hour), 50, 0)
	createHourlyTraffic(t, app, uploader.Id, first.Id, trafficDay1.AddDate(0, 0, 1), 9999, 0)
	idle := newUsersTestRecord(t, app, "idle@example.com", "idle-auth")
	createHourlyTraffic(t, app, idle.Id, first.Id, trafficDay1.Add(time.Hour), 0, 0)

	mux := newAnnouncementMux(t, app)
	get := func(sort string) []UserTraffic {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, topUsersPath(sort), nil)
		req.Header.Set("Authorization", token)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		var body PanelUserTrafficResponse
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil || res.Code != http.StatusOK {
			t.Fatalf("sort %q: status %d, body %s", sort, res.Code, res.Body)
		}
		return body.ByUser
	}

	byTotal := get("")
	if len(byTotal) != 10 || byTotal[0].User.Email != "u12@example.com" || byTotal[0].Rx != 2400 || byTotal[9].User.Email != "u3@example.com" {
		t.Fatalf("default ranking = %+v, want u12 (2400 rx over both nodes) .. u3", byTotal)
	}
	if !slices.Equal(byTotal, get("rx")) {
		t.Fatal("rx ranking should match total when only rx differs")
	}
	byTx := get("tx")
	if len(byTx) != 10 || byTx[0].User.ID != uploader.Id || byTx[0].Tx != 50 {
		t.Fatalf("tx ranking = %+v, want the uploader first with in-range bytes only", byTx)
	}
	for _, row := range byTx {
		if row.User.ID == idle.Id {
			t.Fatal("a user without traffic was ranked")
		}
	}

	userToken, err := uploader.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		path, token string
		want        int
	}{
		"unknown sort":  {topUsersPath("email"), token, http.StatusBadRequest},
		"missing range": {"/api/panel/users/traffic/summary", token, http.StatusBadRequest},
		"plain user":    {topUsersPath(""), userToken, http.StatusForbidden},
		"anonymous":     {topUsersPath(""), "", http.StatusUnauthorized},
	} {
		if got := serveAs(mux, http.MethodGet, tc.path, tc.token); got != tc.want {
			t.Errorf("%s: status %d, want %d", name, got, tc.want)
		}
	}
}
