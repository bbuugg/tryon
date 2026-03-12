package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"server/internal/controller/passport"
	"server/internal/controller/tryon"
	"server/internal/controller/video"
	"server/internal/controller/workflow"
	tryonlogic "server/internal/logic/tryon"
	_ "server/internal/logic/video"
	"server/internal/middleware"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()
			s.SetServerRoot("resource/public")
			tryonlogic.StartWorker(ctx)
			s.BindMiddleware("/api/try-on/file/upload", middleware.RequireLogin)
			s.BindMiddleware("/api/workflow/file/upload", middleware.RequireLogin)
			s.BindMiddleware("/api/workflow/definition/save", middleware.RequireLogin)
			s.BindMiddleware("/api/workflow/run/create", middleware.RequireLogin)
			s.BindMiddleware("/api/workflow/run/detail", middleware.RequireLogin)
			s.BindMiddleware("/api/try-on/task/create", middleware.RequireLogin)
			s.BindMiddleware("/api/workflow/task/create", middleware.RequireLogin)
			s.BindMiddleware("/api/try-on/task/detail", middleware.RequireLogin)
			s.BindMiddleware("/api/workflow/task/detail", middleware.RequireLogin)
			s.BindMiddleware("/api/try-on/task/public/update", middleware.RequireLogin)
			s.BindMiddleware("/api/try-on/task/list", middleware.RequireLogin)
			s.BindMiddleware("/api/try-on/provider/manage/list", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/provider/manage/save", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/provider/manage/delete", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/model/manage/list", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/model/manage/save", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/model/manage/delete", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/user/manage/list", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/user/manage/disable", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/user/manage/points/update", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/wallet/ledger/my/list", middleware.RequireLogin)
			s.BindMiddleware("/api/try-on/task/manage/delete", middleware.RequireRoot)
			s.BindMiddleware("/api/video/character/list", middleware.RequireLogin)
			s.BindMiddleware("/api/video/scene/list", middleware.RequireLogin)
			s.BindMiddleware("/api/video/project/detail", middleware.RequireLogin)
			s.BindMiddleware("/api/video/project/save", middleware.RequireLogin)
			s.BindMiddleware("/api/video/shot/snapshot/create", middleware.RequireLogin)
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					passport.NewV1(),
					tryon.NewV1(),
					workflow.NewV1(),
					video.NewV1(),
				)
			})
			s.Run()
			return nil
		},
	}
)
