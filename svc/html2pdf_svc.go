package svc

import (
	"context"
	"fmt"
	"log/slog"
	"niexq-html2pdf/conf"
	"niexq-html2pdf/models"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/niexqc/nlibs/ntools"
)

// Html2PdfSvc HTML、URL 与 PDF 的转换。
type Html2PdfSvc struct {
	AppConf *conf.AppConf
	chrome  *chromeRunner
}

// NewHtml2PdfSvc 创建转换服务，并准备结果目录。Chrome 在第一次转换时启动。
func NewHtml2PdfSvc(appConf *conf.AppConf) *Html2PdfSvc {
	if err := os.MkdirAll(appConf.ChromeConf.Pdfdir, 0777); err != nil {
		slog.Error("创建结果目录失败", "dir", appConf.ChromeConf.Pdfdir, "err", err)
	}
	return &Html2PdfSvc{
		AppConf: appConf,
		chrome:  newChromeRunner(appConf.ChromeConf.ExecPath),
	}
}

// Url2Pdf 打开 URL 并打印成 PDF。成功时 data 为相对路径。
func (s *Html2PdfSvc) Url2Pdf(req *models.Url2PdfReq) (string, error) {
	fileName, err := s.chrome.printUrl(req.HttpUrl, &req.BasePdfReq, s.createFilePath)
	if err != nil {
		return "", fmt.Errorf("HttpUrl转PDF失败:%s", err.Error())
	}
	return fileName, nil
}

// Html2Pdf 把 HTML 落成临时文件后打印成 PDF。
func (s *Html2PdfSvc) Html2Pdf(req *models.HtmlPdfReq) (string, error) {
	htmlFileName, _ := filepath.Abs(s.createFilePath("html"))
	if _, err := ntools.GetFileDirExt().WriteFileContent(htmlFileName, req.HtmlTxt, false); err != nil {
		return "", fmt.Errorf("HttpUrl转PDF失败:%s", err.Error())
	}
	fileName, err := s.chrome.printUrl("file://"+htmlFileName, &req.BasePdfReq, s.createFilePath)
	if err != nil {
		return "", fmt.Errorf("HttpUrl转PDF失败:%s", err.Error())
	}
	return fileName, nil
}

// Url2Img 打开 URL 后截图。成功时 data 为相对路径。
func (s *Html2PdfSvc) Url2Img(req *models.Url2ImgReq) (string, error) {
	fileName, err := s.chrome.captureUrl(req.HttpUrl, &req.BaseImgReq, s.createFilePath)
	if err != nil {
		return "", fmt.Errorf("URL转图片失败:%s", err.Error())
	}
	return fileName, nil
}

// Html2Img 把 HTML 落成临时文件后截图。
func (s *Html2PdfSvc) Html2Img(req *models.Html2ImgReq) (string, error) {
	htmlFileName, _ := filepath.Abs(s.createFilePath("html"))
	if _, err := ntools.GetFileDirExt().WriteFileContent(htmlFileName, req.HtmlTxt, false); err != nil {
		return "", fmt.Errorf("HTML转图片失败:%s", err.Error())
	}
	fileName, err := s.chrome.captureUrl("file://"+htmlFileName, &req.BaseImgReq, s.createFilePath)
	if err != nil {
		return "", fmt.Errorf("HTML转图片失败:%s", err.Error())
	}
	return fileName, nil
}

// Pdf2Img 把已有 PDF 按页渲成图片。成功时 data 为路径数组。
func (s *Html2PdfSvc) Pdf2Img(ctx context.Context, req *models.Pdf2ImgReq) ([]string, error) {
	files, err := renderPdfToImages(ctx, req, s.createFilePath)
	if err != nil {
		return nil, fmt.Errorf("PDF转图片失败:%s", err.Error())
	}
	return files, nil
}

func (s *Html2PdfSvc) createFilePath(suffix string) string {
	ymd := time.Now().Format("2006-01-02")
	items := []string{s.AppConf.ChromeConf.Pdfdir}
	items = append(items, strings.Split(ymd, "-")...)
	items = append(items, ntools.UUIDStr(true)+"."+suffix)
	return ntools.GetFileDirExt().JoinPath(items...)
}
