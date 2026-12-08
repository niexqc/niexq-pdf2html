package ctrl

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed debug.html
var debugPageHTML []byte

// DebugPage 内置接口调试页。页面打进二进制，运行时不另放静态文件。
func (ctrl *PubCtrl) DebugPage(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-cache")
	ctx.Data(http.StatusOK, "text/html; charset=utf-8", debugPageHTML)
}
