package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"server/internal/controller/passport"
	"server/internal/controller/tryon"
	tryonlogic "server/internal/logic/tryon"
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
			s.BindMiddleware("/api/passport/agreement/accept", middleware.RequireLogin)
			s.BindMiddleware("/api/try-on/file/upload", middleware.RequireAcceptedAgreement)
			s.BindMiddleware("/api/try-on/task/create", middleware.RequireAcceptedAgreement)
			s.BindMiddleware("/api/try-on/task/detail", middleware.RequireAcceptedAgreement)
			s.BindMiddleware("/api/try-on/task/list", middleware.RequireAcceptedAgreement)
			s.BindMiddleware("/api/try-on/provider/manage/list", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/provider/manage/save", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/provider/manage/delete", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/model/manage/list", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/model/manage/save", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/model/manage/delete", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/user/manage/list", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/user/manage/disable", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/task/manage/list", middleware.RequireRoot)
			s.BindMiddleware("/api/try-on/task/manage/delete", middleware.RequireRoot)
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					passport.NewV1(),
					tryon.NewV1(),
				)
			})
			s.Run()
			return nil
		},
	}
)
