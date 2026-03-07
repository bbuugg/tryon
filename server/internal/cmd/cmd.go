package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"server/internal/controller/hello"
	"server/internal/controller/passport"
	"server/internal/controller/tryon"
	tryonlogic "server/internal/logic/tryon"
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
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					hello.NewV1(),
					passport.NewV1(),
					tryon.NewV1(),
				)
			})
			s.Run()
			return nil
		},
	}
)
