package api

import (
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/cache"
)

const cacheHookSnapshotMaxEntries = 8192

type userSnapshot struct {
	status               string
	verified             bool
	subscriptionRequired bool
	email                string
}

type nodeSnapshot struct {
	name      string
	deletedAt string
}

func snapshotFromUser(rec *core.Record) userSnapshot {
	return userSnapshot{
		status:               rec.GetString("status"),
		verified:             rec.GetBool("verified"),
		subscriptionRequired: rec.GetBool("subscription_required"),
		email:                rec.GetString("email"),
	}
}

func snapshotFromNode(rec *core.Record) nodeSnapshot {
	return nodeSnapshot{
		name:      rec.GetString("name"),
		deletedAt: rec.GetString("deleted_at"),
	}
}

// bindCacheInvalidation wires PocketBase record hooks so mutations through any
// path (panel API, Management API, Collector, or PocketBase /_/) invalidate
// affected caches strictly after transaction commit.
func (h *Handlers) bindCacheInvalidation() {
	if h.cache == nil {
		return
	}
	h.bindSimpleCollectionInvalidation("app_settings", h.cache.invalidateSettings)
	h.bindSimpleCollectionInvalidation("ignored_connection_ips", h.cache.invalidateIgnoredIPs)
	h.bindSimpleCollectionInvalidation("resource_links", h.cache.invalidateResourceLinks)
	h.bindSimpleCollectionInvalidation("announcements", h.cache.invalidatePinnedAnnouncements)
	h.bindSimpleCollectionInvalidation("oidc_signing_keys", h.cache.invalidateOIDCJWKS)
	h.bindSimpleCollectionInvalidation("monitor_observations", h.cache.invalidateNodeSpeedStats)
	h.bindSimpleCollectionInvalidation(trafficDailyTable, h.cache.invalidateTraffic)

	h.bindTrafficHourlyInvalidation()
	h.bindAuthAndSubscriptionInvalidation()
	h.bindUserCacheInvalidation()
	h.bindNodeCacheInvalidation()
}

func (h *Handlers) bindSimpleCollectionInvalidation(collection string, invalidate func()) {
	h.app.OnRecordAfterCreateSuccess(collection).BindFunc(func(e *core.RecordEvent) error {
		invalidate()
		return e.Next()
	})
	h.app.OnRecordAfterUpdateSuccess(collection).BindFunc(func(e *core.RecordEvent) error {
		invalidate()
		return e.Next()
	})
	h.app.OnRecordAfterDeleteSuccess(collection).BindFunc(func(e *core.RecordEvent) error {
		invalidate()
		return e.Next()
	})
}

func (h *Handlers) bindTrafficHourlyInvalidation() {
	h.app.OnRecordAfterCreateSuccess(trafficHourlyTable).BindFunc(func(e *core.RecordEvent) error {
		h.cache.invalidateTraffic()
		h.cache.invalidateHourlyBoundaryIfEmpty()
		return e.Next()
	})
	h.app.OnRecordAfterUpdateSuccess(trafficHourlyTable).BindFunc(func(e *core.RecordEvent) error {
		h.cache.invalidateTraffic()
		return e.Next()
	})
	h.app.OnRecordAfterDeleteSuccess(trafficHourlyTable).BindFunc(func(e *core.RecordEvent) error {
		h.cache.invalidateTraffic()
		h.cache.invalidateHourlyBoundary()
		return e.Next()
	})
}

func (h *Handlers) bindAuthAndSubscriptionInvalidation() {
	invalidateAuthStrings := func(e *core.RecordEvent) error {
		h.cache.invalidateAllNodeAuth()
		if userID := e.Record.GetString("user"); userID != "" {
			h.cache.invalidateCurrentAuthUser(userID)
		} else {
			h.cache.invalidateAllCurrentAuth()
		}
		return e.Next()
	}
	h.app.OnRecordAfterCreateSuccess("user_auth_strings").BindFunc(invalidateAuthStrings)
	h.app.OnRecordAfterUpdateSuccess("user_auth_strings").BindFunc(invalidateAuthStrings)
	h.app.OnRecordAfterDeleteSuccess("user_auth_strings").BindFunc(invalidateAuthStrings)

	invalidateUserSub := func(e *core.RecordEvent) error {
		h.cache.invalidateNodeAuthUser(e.Record.GetString("user"))
		return e.Next()
	}
	h.app.OnRecordAfterCreateSuccess("user_subscriptions").BindFunc(invalidateUserSub)
	h.app.OnRecordAfterUpdateSuccess("user_subscriptions").BindFunc(invalidateUserSub)
	h.app.OnRecordAfterDeleteSuccess("user_subscriptions").BindFunc(invalidateUserSub)

	invalidateSubTypes := func(e *core.RecordEvent) error {
		h.cache.invalidateAllNodeAuth()
		return e.Next()
	}
	h.app.OnRecordAfterUpdateSuccess("subscription_types").BindFunc(invalidateSubTypes)
	h.app.OnRecordAfterDeleteSuccess("subscription_types").BindFunc(invalidateSubTypes)
}

// bindUserCacheInvalidation tracks committed user snapshots so repeated saves
// on the same *core.Record (whose Original() is only set on scan) still detect
// transitions, while routine metadata and usage counter writes keep caches warm.
func (h *Handlers) bindUserCacheInvalidation() {
	snapshots := cache.New[string, userSnapshot](cacheHookSnapshotMaxEntries)
	const snapshotTTL = 24 * time.Hour

	h.app.OnRecordAfterCreateSuccess("users").BindFunc(func(e *core.RecordEvent) error {
		snapshots.Set(e.Record.Id, snapshotFromUser(e.Record), snapshotTTL)
		h.cache.invalidateUserStats()
		return e.Next()
	})
	h.app.OnRecordAfterUpdateSuccess("users").BindFunc(func(e *core.RecordEvent) error {
		curr := snapshotFromUser(e.Record)
		prev, seen := snapshots.Get(e.Record.Id)
		if !seen {
			prev = snapshotFromUser(e.Record.Original())
		}
		snapshots.Set(e.Record.Id, curr, snapshotTTL)

		if prev.status != curr.status || prev.verified != curr.verified || prev.subscriptionRequired != curr.subscriptionRequired {
			h.cache.invalidateNodeAuthUser(e.Record.Id)
		}
		if prev.status != curr.status {
			h.cache.invalidateUserStats()
		}
		if prev.email != curr.email {
			h.cache.invalidateTraffic()
		}
		return e.Next()
	})
	h.app.OnRecordAfterDeleteSuccess("users").BindFunc(func(e *core.RecordEvent) error {
		snapshots.Delete(e.Record.Id)
		h.cache.invalidateUserStats()
		h.cache.invalidateNodeAuthUser(e.Record.Id)
		h.cache.invalidateCurrentAuthUser(e.Record.Id)
		h.cache.invalidateTraffic()
		return e.Next()
	})
}

// bindNodeCacheInvalidation ignores periodic poll telemetry updates (speed,
// last_polled_at, online_devices) so traffic caches only clear when node
// identity or visibility actually changes.
func (h *Handlers) bindNodeCacheInvalidation() {
	snapshots := cache.New[string, nodeSnapshot](cacheHookSnapshotMaxEntries)
	const snapshotTTL = 24 * time.Hour

	h.app.OnRecordAfterCreateSuccess("nodes").BindFunc(func(e *core.RecordEvent) error {
		snapshots.Set(e.Record.Id, snapshotFromNode(e.Record), snapshotTTL)
		h.cache.invalidateTraffic()
		h.cache.invalidateNodeSpeedStats()
		return e.Next()
	})
	h.app.OnRecordAfterUpdateSuccess("nodes").BindFunc(func(e *core.RecordEvent) error {
		curr := snapshotFromNode(e.Record)
		prev, seen := snapshots.Get(e.Record.Id)
		if !seen {
			prev = snapshotFromNode(e.Record.Original())
		}
		snapshots.Set(e.Record.Id, curr, snapshotTTL)

		if prev.name != curr.name || prev.deletedAt != curr.deletedAt {
			h.cache.invalidateTraffic()
		}
		return e.Next()
	})
	h.app.OnRecordAfterDeleteSuccess("nodes").BindFunc(func(e *core.RecordEvent) error {
		snapshots.Delete(e.Record.Id)
		h.cache.invalidateTraffic()
		h.cache.invalidateNodeSpeedStats()
		return e.Next()
	})
}
