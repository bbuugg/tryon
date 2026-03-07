package main

import (
	_ "server/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"server/internal/cmd"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
