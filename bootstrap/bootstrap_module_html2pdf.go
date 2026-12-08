package bootstrap

import (
	"niexq-html2pdf/conf"
	"niexq-html2pdf/ctrl"
	"niexq-html2pdf/svc"

	"github.com/gin-gonic/gin"
)

// Html2PdfModule HTML、URL、PDF 转换。
type Html2PdfModule struct {
	Html2PdfSvc *svc.Html2PdfSvc
	PubCtrl     *ctrl.PubCtrl
}

func newHtml2PdfModule(appConf *conf.AppConf, base *BaseModule) *Html2PdfModule {
	html2PdfSvc := svc.NewHtml2PdfSvc(appConf)
	pubCtrl := &ctrl.PubCtrl{
		NGin:        base.Ngin,
		NValider:    base.NValider,
		Conf:        appConf,
		Html2PdfSvc: html2PdfSvc,
	}
	return &Html2PdfModule{Html2PdfSvc: html2PdfSvc, PubCtrl: pubCtrl}
}

// registerRoutes 注册内置调试页和五个 POST 接口。
func (m *Html2PdfModule) registerRoutes(svrGrp *gin.RouterGroup) {
	svrGrp.GET("/", m.PubCtrl.DebugPage)
	svrGrp.GET("/index.html", m.PubCtrl.DebugPage)
	pub := svrGrp.Group("/pub")
	pub.POST("/url2Pdf.do", m.PubCtrl.Url2Pdf)
	pub.POST("/html2Pdf.do", m.PubCtrl.Html2Pdf)
	pub.POST("/url2Img.do", m.PubCtrl.Url2Img)
	pub.POST("/html2Img.do", m.PubCtrl.Html2Img)
	pub.POST("/pdf2Img.do", m.PubCtrl.Pdf2Img)
}
