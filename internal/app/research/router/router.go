package router


import (
    "context"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/tiger1103/gfast/v3/internal/app/system/service"
    "github.com/tiger1103/gfast/v3/library/libRouter"
)


var R = new(Router)


type Router struct{}


func (router *Router) BindController(ctx context.Context, group *ghttp.RouterGroup) {
    group.Group("/research", func(group *ghttp.RouterGroup) {
        //Login verification interception
        service.GfToken().Middleware(group)
        //contextinterceptor
        group.Middleware(service.Middleware().Ctx, service.Middleware().Auth)
        //Backend operation logging
        group.Hook("/*", ghttp.HookAfterOutput, service.OperateLog().OperationLog)
        //Auto-bind the defined controller
        if err := libRouter.RouterAutoBind(ctx, router, group); err != nil {
            panic(err)
        }
    })
}
