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
)

func InitializeCache(){
	StringCache = ttlcache.New(ttlcache.WithTTL[string, string](5 * time.Minute))
	BlacklistedTokensCache = ttlcache.New[string, bool]()
	UserDetailsCache = ttlcache.New(ttlcache.WithTTL[string, database.GetUserDetailsRow](15 * time.Minute))


	go StringCache.Start()
	go BlacklistedTokensCache.Start()
	go UserDetailsCache.Start()
}

func StopCache(){
	go StringCache.Stop()
	go BlacklistedTokensCache.Stop()
	go UserDetailsCache.Stop()
}


