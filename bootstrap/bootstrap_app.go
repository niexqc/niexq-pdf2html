// Package bootstrap 装配应用、注册路由并启动 HTTP 服务。
package bootstrap

import (
	"fmt"
	"log/slog"
	"net/http"
	"niexq-html2pdf/conf"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/niexqc/nlibs/ngin"
)

// App 应用容器。
type App struct {
	*BaseModule
	*Html2PdfModule
}

// NewApp 装配基础模块和转换模块。
func NewApp(appConf *conf.AppConf) *App {
	base := newBaseModule(appConf)
	return &App{
		BaseModule:     base,
		Html2PdfModule: newHtml2PdfModule(appConf, base),
	}
}

// NginConfRouter 注册中间件和路由。
//
// 结果文件挂在站点根路径 /{pdfdir}。接口返回的 data 仍是 pdfdir/年/月/日/文件名，
// 调用方继续用 baseUrl + "/" + data 下载。
func (app *App) NginConfRouter(appConf *conf.AppConf) {
	app.Ngin.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"*"},
		AllowHeaders:     []string{"*"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))
	app.Ngin.Static("/"+appConf.ChromeConf.Pdfdir, appConf.ChromeConf.Pdfdir)
	app.Ngin.GinEngine.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/"+appConf.Server.AppName+"/")
	})

	svrGrp := app.Ngin.GinEngine.Group("/" + appConf.Server.AppName)
	svrGrp.Use(ngin.RecoveryHandlerFunc())
	svrGrp.Use(ngin.HeaderSetHandlerFunc())
	svrGrp.Use(ngin.LoggerHandlerFunc(false))
	app.Html2PdfModule.registerRoutes(svrGrp)
}

// ServerStart 启动 HTTP 服务并阻塞直到进程退出。
func (app *App) ServerStart(appConf *conf.AppConf) {
	svr := &http.Server{
		Addr:         fmt.Sprintf(":%d", appConf.Server.ServerPort),
		Handler:      app.Ngin.GinEngine,
		ReadTimeout:  time.Duration(appConf.SevrReadTimeout) * time.Second,
		WriteTimeout: time.Duration(appConf.SevrWriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(appConf.SevrIdleTimeout) * time.Second,
	}
	slog.Info("服务启动...", "端口", appConf.Server.ServerPort)
	slog.Info("接口调试页", "地址", fmt.Sprintf("http://127.0.0.1:%d/%s/", appConf.Server.ServerPort, appConf.Server.AppName))
	if err := svr.ListenAndServe(); err != nil {
		slog.Error("服务启动失败:", "err", err)
		panic(err)
	}
}
