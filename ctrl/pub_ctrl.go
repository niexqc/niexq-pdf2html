package ctrl

import (
	"net/http"
	"niexq-html2pdf/conf"
	"niexq-html2pdf/models"
	"niexq-html2pdf/svc"

	"github.com/gin-gonic/gin"
	"github.com/niexqc/nlibs/ngin"
)

// PubCtrl 对外转换接口。请求体和成功时的 data 与原接口一致。
type PubCtrl struct {
	NGin        *ngin.NGin
	NValider    *ngin.NValider
	Conf        *conf.AppConf
	Html2PdfSvc *svc.Html2PdfSvc
}

// Url2Pdf URL 转 PDF。
func (ctrl *PubCtrl) Url2Pdf(ctx *gin.Context) {
	req, err := ngin.ShouldBindJSON[models.Url2PdfReq](ctx, ctrl.NValider)
	if err != nil {
		panic(err)
	}
	fileName, err := ctrl.Html2PdfSvc.Url2Pdf(req)
	ctx.JSON(http.StatusOK, ngin.VoIfErr(fileName, err))
}

// Html2Pdf HTML 文本转 PDF。
func (ctrl *PubCtrl) Html2Pdf(ctx *gin.Context) {
	req, err := ngin.ShouldBindJSON[models.HtmlPdfReq](ctx, ctrl.NValider)
	if err != nil {
		panic(err)
	}
	fileName, err := ctrl.Html2PdfSvc.Html2Pdf(req)
	ctx.JSON(http.StatusOK, ngin.VoIfErr(fileName, err))
}

// Url2Img URL 转 PNG 或 JPG。
func (ctrl *PubCtrl) Url2Img(ctx *gin.Context) {
	req, err := ngin.ShouldBindJSON[models.Url2ImgReq](ctx, ctrl.NValider)
	if err != nil {
		panic(err)
	}
	fileName, err := ctrl.Html2PdfSvc.Url2Img(req)
	ctx.JSON(http.StatusOK, ngin.VoIfErr(fileName, err))
}

// Html2Img HTML 文本转 PNG 或 JPG。
func (ctrl *PubCtrl) Html2Img(ctx *gin.Context) {
	req, err := ngin.ShouldBindJSON[models.Html2ImgReq](ctx, ctrl.NValider)
	if err != nil {
		panic(err)
	}
	fileName, err := ctrl.Html2PdfSvc.Html2Img(req)
	ctx.JSON(http.StatusOK, ngin.VoIfErr(fileName, err))
}

// Pdf2Img 已有 PDF 按页转 PNG 或 JPG。data 是路径数组。
func (ctrl *PubCtrl) Pdf2Img(ctx *gin.Context) {
	req, err := ngin.ShouldBindJSON[models.Pdf2ImgReq](ctx, ctrl.NValider)
	if err != nil {
		panic(err)
	}
	files, err := ctrl.Html2PdfSvc.Pdf2Img(ctx.Request.Context(), req)
	ctx.JSON(http.StatusOK, ngin.VoIfErr(files, err))
}
