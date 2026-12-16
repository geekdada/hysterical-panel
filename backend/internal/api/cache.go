package api

import (
	"sync"
	"time"

	"hysterical-panel/internal/cache"
	"hysterical-panel/internal/oidc"
)

const (
	cacheNodeAuthAllowedTTL       = 15 * time.Second
	cacheNodeAuthDeniedTTL        = 5 * time.Second
	cacheNodeAuthMaxEntries       = 4096
	cacheHourlyBoundaryTTL        = 5 * time.Minute
	cacheTrafficTTL               = 15 * time.Second
	cacheTrafficMaxEntries        = 512
	cacheNodeSpeedStatsTTL        = 15 * time.Second
	cacheNodeSpeedStatsMaxEntries = 256
	cacheSettingsTTL              = 60 * time.Second
	cacheIgnoredIPsTTL            = 5 * time.Minute
	cacheUserStatsTTL             = 30 * time.Second
	cacheDatabaseStatsTTL         = 15 * time.Second
	cacheResourceLinksTTL         = 5 * time.Minute
	cachePinnedAnnouncementsTTL   = 5 * time.Minute
	cacheOIDCJWKSTTL              = 60 * time.Second
	cacheCurrentAuthTTL           = 5 * time.Minute
	cacheCurrentAuthMaxEntries    = 4096
)

type nodeAuthDecision struct {
	Allowed bool
	UserID  string
	Status  int
	Reason  string
}

type hourlyBoundary struct {
	Day       time.Time
	HasHourly bool
}

// panelCache holds all bounded in-process caches for hot read paths.
// Every method tolerates a nil receiver so tests constructing &Handlers{app: app}
// directly bypass caching without setup boilerplate.
type panelCache struct {
	now func() time.Time

	nodeAuth       *cache.Store[string, nodeAuthDecision]
	authKeysMu     sync.Mutex
	authKeysByUser map[string]map[string]struct{}

	hourlyBoundary      *cache.Store[string, hourlyBoundary]
	traffic             *cache.Store[string, any]
	nodeSpeed           *cache.Store[string, map[string]nodeSpeedStats]
	settings            *cache.Store[string, settings]
	ignoredIPs          *cache.Store[string, map[string]struct{}]
	userStats           *cache.Store[string, UserStatsResponse]
	databaseStats       *cache.Store[string, DatabaseStatsResponse]
	resourceLinks       *cache.Store[string, []ResourceLink]
	pinnedAnnouncements *cache.Store[string, PinnedAnnouncementsResponse]
	oidcJWKS            *cache.Store[string, oidc.JWKS]
	currentAuth         *cache.Store[string, string]
}

func newPanelCache() *panelCache {
	return newPanelCacheWithClock(time.Now)
}

func newPanelCacheWithClock(now func() time.Time) *panelCache {
	if now == nil {
		now = time.Now
	}
	return &panelCache{
		now:                 now,
		nodeAuth:            cache.NewWithClock[string, nodeAuthDecision](cacheNodeAuthMaxEntries, now),
		authKeysByUser:      make(map[string]map[string]struct{}),
		hourlyBoundary:      cache.NewWithClock[string, hourlyBoundary](1, now),
		traffic:             cache.NewWithClock[string, any](cacheTrafficMaxEntries, now),
		nodeSpeed:           cache.NewWithClock[string, map[string]nodeSpeedStats](cacheNodeSpeedStatsMaxEntries, now),
		settings:            cache.NewWithClock[string, settings](1, now),
		ignoredIPs:          cache.NewWithClock[string, map[string]struct{}](1, now),
		userStats:           cache.NewWithClock[string, UserStatsResponse](1, now),
		databaseStats:       cache.NewWithClock[string, DatabaseStatsResponse](1, now),
		resourceLinks:       cache.NewWithClock[string, []ResourceLink](1, now),
		pinnedAnnouncements: cache.NewWithClock[string, PinnedAnnouncementsResponse](1, now),
		oidcJWKS:            cache.NewWithClock[string, oidc.JWKS](1, now),
		currentAuth:         cache.NewWithClock[string, string](cacheCurrentAuthMaxEntries, now),
	}
}

func (c *panelCache) registerNodeAuthKey(userID, key string) {
	if c == nil || userID == "" {
		return
	}
	c.authKeysMu.Lock()
	defer c.authKeysMu.Unlock()
	keys := c.authKeysByUser[userID]
	if keys == nil {
		keys = make(map[string]struct{}, 2)
		c.authKeysByUser[userID] = keys
	}
	keys[key] = struct{}{}
}

func (c *panelCache) invalidateNodeAuthUser(userID string) {
	if c == nil || userID == "" {
		return
	}
	c.authKeysMu.Lock()
	keys := c.authKeysByUser[userID]
	delete(c.authKeysByUser, userID)
	c.authKeysMu.Unlock()

	if len(keys) == 0 {
		// Prevent an in-flight load for this user from populating stale data.
		c.nodeAuth.BumpGeneration()
		return
	}
	for k := range keys {
		c.nodeAuth.Delete(k)
	}
}

func (c *panelCache) invalidateAllNodeAuth() {
	if c == nil {
		return
	}
	c.authKeysMu.Lock()
	clear(c.authKeysByUser)
	c.authKeysMu.Unlock()
	c.nodeAuth.Clear()
}

func (c *panelCache) invalidateHourlyBoundary() {
	if c == nil {
		return
	}
	c.hourlyBoundary.Clear()
}

func (c *panelCache) invalidateHourlyBoundaryIfEmpty() {
	if c == nil {
		return
	}
	if b, ok := c.hourlyBoundary.Get("hourly"); ok && !b.HasHourly {
		c.hourlyBoundary.Clear()
	}
}

func (c *panelCache) invalidateTraffic() {
	if c == nil {
		return
	}
	c.traffic.Clear()
}

func (c *panelCache) invalidateNodeSpeedStats() {
	if c == nil {
		return
	}
	c.nodeSpeed.Clear()
}

func (c *panelCache) invalidateSettings() {
	if c == nil {
		return
	}
	c.settings.Clear()
}

func (c *panelCache) invalidateIgnoredIPs() {
	if c == nil {
		return
	}
	c.ignoredIPs.Clear()
}

func (c *panelCache) invalidateUserStats() {
	if c == nil {
		return
	}
	c.userStats.Clear()
}

func (c *panelCache) invalidateDatabaseStats() {
	if c == nil {
		return
	}
	c.databaseStats.Clear()
}

func (c *panelCache) invalidateResourceLinks() {
	if c == nil {
		return
	}
	c.resourceLinks.Clear()
}

func (c *panelCache) invalidatePinnedAnnouncements() {
	if c == nil {
		return
	}
	c.pinnedAnnouncements.Clear()
}

func (c *panelCache) invalidateOIDCJWKS() {
	if c == nil {
		return
	}
	c.oidcJWKS.Clear()
}

func (c *panelCache) invalidateCurrentAuthUser(userID string) {
	if c == nil || userID == "" {
		return
	}
	c.currentAuth.Delete(userID)
}

func (c *panelCache) invalidateAllCurrentAuth() {
	if c == nil {
		return
	}
	c.currentAuth.Clear()
}
