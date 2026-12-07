package models

// BasePdfReq 打印参数，字段与原接口一致。
type BasePdfReq struct {
	Landscape           bool    `json:"landscape,omitempty" zhdesc:"横向"`
	DisplayHeaderFooter bool    `json:"displayHeaderFooter,omitempty" zhdesc:"显示页眉页脚"`
	PrintBackground     bool    `json:"printBackground,omitempty" zhdesc:"打印背景"`
	PaperWidth          float64 `json:"paperWidth,omitempty" zhdesc:"纸张宽度"`
	PaperHeight         float64 `json:"paperHeight,omitempty" zhdesc:"纸张高度"`
	MarginTop           float64 `json:"marginTop" zhdesc:"上边距"`
	MarginBottom        float64 `json:"marginBottom" zhdesc:"下边距"`
	MarginLeft          float64 `json:"marginLeft" zhdesc:"左边距"`
	MarginRight         float64 `json:"marginRight" zhdesc:"右边距"`
	PageRanges          string  `json:"pageRanges,omitempty" zhdesc:"页码范围"`
}

// Url2PdfReq URL 转 PDF。
type Url2PdfReq struct {
	BasePdfReq
	HttpUrl string `json:"httpUrl" binding:"required" zhdesc:"URL路径"`
}

// HtmlPdfReq HTML 文本转 PDF。
type HtmlPdfReq struct {
	BasePdfReq
	HtmlTxt string `json:"htmlTxt" binding:"required" zhdesc:"Html内容"`
}

// BaseImgReq 页面截图参数。未传 viewportOnly 时截整页。
type BaseImgReq struct {
	Format       string  `json:"format,omitempty" zhdesc:"图片格式"`
	Quality      int64   `json:"quality,omitempty" zhdesc:"jpg质量"`
	ViewportOnly bool    `json:"viewportOnly,omitempty" zhdesc:"只截视口"`
	Width        int64   `json:"width,omitempty" zhdesc:"视口宽度"`
	Height       int64   `json:"height,omitempty" zhdesc:"视口高度"`
	Scale        float64 `json:"scale,omitempty" zhdesc:"设备缩放"`
}

// Url2ImgReq URL 转图片。
type Url2ImgReq struct {
	BaseImgReq
	HttpUrl string `json:"httpUrl" binding:"required" zhdesc:"URL路径"`
}

// Html2ImgReq HTML 文本转图片。
type Html2ImgReq struct {
	BaseImgReq
	HtmlTxt string `json:"htmlTxt" binding:"required" zhdesc:"Html内容"`
}

// Pdf2ImgReq 已有 PDF 转图片。pdfUrl 与 pdfBase64 至少填一个。
type Pdf2ImgReq struct {
	Format     string `json:"format,omitempty" zhdesc:"图片格式"`
	Quality    int64  `json:"quality,omitempty" zhdesc:"jpg质量"`
	Dpi        int    `json:"dpi,omitempty" zhdesc:"渲染分辨率"`
	PageRanges string `json:"pageRanges,omitempty" zhdesc:"页码范围"`
	PdfUrl     string `json:"pdfUrl,omitempty" zhdesc:"PDF地址"`
	PdfBase64  string `json:"pdfBase64,omitempty" zhdesc:"PDF的base64"`
}
