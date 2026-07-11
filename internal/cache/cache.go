package cache

import (
	"time"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/jellydator/ttlcache/v3"
)

var (
	StringCache *ttlcache.Cache[string, string]
	BlacklistedTokensCache *ttlcache.Cache[string, bool]
	UserDetailsCache *ttlcache.Cache[string, database.GetUserDetailsRow]
	PoliciesCache *ttlcache.Cache[string, []database.Policy]
	PlansCache *ttlcache.Cache[string, []database.SubscriptionPlan]
)

func InitializeCache(){
	StringCache = ttlcache.New(ttlcache.WithTTL[string, string](5 * time.Minute))
	BlacklistedTokensCache = ttlcache.New[string, bool]()
	UserDetailsCache = ttlcache.New(ttlcache.WithTTL[string, database.GetUserDetailsRow](15 * time.Minute))
	PoliciesCache = ttlcache.New(ttlcache.WithTTL[string, []database.Policy](1 * time.Hour))
	PlansCache = ttlcache.New(ttlcache.WithTTL[string, []database.SubscriptionPlan](24 * time.Hour))



	go StringCache.Start()
	go BlacklistedTokensCache.Start()
	go UserDetailsCache.Start()
	go PoliciesCache.Start()
	go PlansCache.Start()
}

func StopCache(){
	go StringCache.Stop()
	go BlacklistedTokensCache.Stop()
	go UserDetailsCache.Stop()
	go PoliciesCache.Stop()
	go PlansCache.Stop()
}


