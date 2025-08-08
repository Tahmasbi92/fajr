/*
* @desc:Cache key
* @company:Yunnan Qixun Technology Co., Ltd
* @Author: yixiaohu
* @Date:   2022/3/9 12:06
 */

package consts

import commonConsts "github.com/tiger1103/gfast/v3/internal/app/common/consts"

const (
	// CacheSysAuthMenu cache menukey
	CacheSysAuthMenu = commonConsts.CachePrefix + "sysAuthMenu"
	// CacheSysDept cache departmentkey
	CacheSysDept = commonConsts.CachePrefix + "sysDept"

	// CacheSysRole role cachekey
	CacheSysRole = commonConsts.CachePrefix + "sysRole"
	// CacheSysWebSet site configuration cachekey
	CacheSysWebSet = commonConsts.CachePrefix + "sysWebSet"
	// CacheSysCmsMenu cmscachekey
	CacheSysCmsMenu = commonConsts.CachePrefix + "sysCmsMenu"

	// CacheSysAuthTag Permission cache tag
	CacheSysAuthTag = commonConsts.CachePrefix + "sysAuthTag"
	// CacheSysModelTag Model cache tag
	CacheSysModelTag = commonConsts.CachePrefix + "sysModelTag"
	// CacheSysCmsTag cmscache tag
	CacheSysCmsTag = commonConsts.CachePrefix + "sysCmsTag"
)
