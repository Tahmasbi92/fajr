/*
* @desc:system base controller
* @company:Yunnan Qixun Technology Co., Ltd
* @Author: yixiaohu
* @Date:   2022/3/4 18:12
 */

package controller

import (
	"github.com/gogf/gf/v2/net/ghttp"
	commonController "github.com/tiger1103/gfast/v3/internal/app/common/controller"
)

type BaseController struct {
	commonController.BaseController
}

// Init Automatically executed initialization method
func (c *BaseController) Init(r *ghttp.Request) {
	c.BaseController.Init(r)
}
