package bootstrap

import (
	"log/slog"
	"niexq-html2pdf/conf"

	"github.com/gin-gonic/gin"
	"github.com/niexqc/nlibs/ngin"
)

// BaseModule 进程内共享的 Gin 和参数校验器。
// 本服务不连数据库、Redis，也不做登录校验。
type BaseModule struct {
	Ngin     *ngin.NGin
	NValider *ngin.NValider
}

func newBaseModule(appConf *conf.AppConf) *BaseModule {
	nValider := ngin.NewNValider("json", "zhdesc")
	nGin := newNgin(appConf, nValider)
	return &BaseModule{Ngin: nGin, NValider: nValider}
}

func newNgin(appConf *conf.AppConf, nValider *ngin.NValider) *ngin.NGin {
	slog.Info("NewNGin ...")
	engine := ngin.NewNGinWithMaxConcurrent(appConf.MaxConcurrent, appConf.MaxMultipartMemory, appConf.MaxRequestSize, nValider)
	if !appConf.Server.GinReleaseMode {
		gin.SetMode(gin.DebugMode)
	}
	return engine
}
