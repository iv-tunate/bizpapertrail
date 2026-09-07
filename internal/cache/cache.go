package cache

import (
	"time"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/jellydator/ttlcache/v3"
)

var (
	StringCache            *ttlcache.Cache[string, string]
	BlacklistedTokensCache *ttlcache.Cache[string, bool]
	UserDetailsCache       *ttlcache.Cache[string, database.GetUserDetailsRow]
	PoliciesCache          *ttlcache.Cache[string, []database.Policy]
	PlansCache             *ttlcache.Cache[string, []database.SubscriptionPlan]
	InventoryCache         *ttlcache.Cache[string, []database.Inventory]
	CustomPolicyCache      *ttlcache.Cache[string, []database.CustomPolicy]
)

func InitializeCache() {
	StringCache = ttlcache.New(ttlcache.WithTTL[string, string](5 * time.Minute))
	BlacklistedTokensCache = ttlcache.New[string, bool]()
	UserDetailsCache = ttlcache.New(ttlcache.WithTTL[string, database.GetUserDetailsRow](15 * time.Minute))
	PoliciesCache = ttlcache.New(ttlcache.WithTTL[string, []database.Policy](24 * time.Hour))
	PlansCache = ttlcache.New(ttlcache.WithTTL[string, []database.SubscriptionPlan](24 * time.Hour))
	InventoryCache = ttlcache.New(ttlcache.WithTTL[string, []database.Inventory](24 * time.Hour))
	CustomPolicyCache = ttlcache.New(ttlcache.WithTTL[string, []database.CustomPolicy](24 * time.Hour))

	go StringCache.Start()
	go BlacklistedTokensCache.Start()
	go UserDetailsCache.Start()
	go PoliciesCache.Start()
	go PlansCache.Start()
	go InventoryCache.Start()
	go CustomPolicyCache.Start()
}

func StopCache() {
	go StringCache.Stop()
	go BlacklistedTokensCache.Stop()
	go UserDetailsCache.Stop()
	go PoliciesCache.Stop()
	go PlansCache.Stop()
	go InventoryCache.Stop()
	go CustomPolicyCache.Stop()
}
