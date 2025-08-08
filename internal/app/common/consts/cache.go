/*
* @desc:Cache related
* @company:Yunnan Qixun Technology Co., Ltd
* @Author: yixiaohu
* @Date:   2022/3/9 11:25
 */

package consts

const (
	// CachePrefix Application cache data prefix
	CachePrefix = "APP:"

	CacheModelMem   = "memory"
	CacheModelRedis = "redis"
	CacheModelDist  = "dist"

	// CacheSysDict Dictionary cache menuKEY
	CacheSysDict = CachePrefix + "sysDict"

	// CacheSysDictTag Dictionary cache tag
	CacheSysDictTag = CachePrefix + "sysDictTag"
	// CacheSysConfigTag System parameter configuration
	CacheSysConfigTag = CachePrefix + "sysConfigTag"
)
