package svc

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"niexq-html2pdf/models"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/niexqc/nlibs/ntools"
)

const (
	defaultPdfDpi = 144
	maxPdfDpi     = 300
	maxPdfBytes   = 80 << 20
)

var (
	pdfiumPool pdfium.Pool
	pdfiumErr  error
	pdfiumOnce sync.Once
)

func renderPdfToImages(ctx context.Context, req *models.Pdf2ImgReq, createFile func(string) string) ([]string, error) {
	format, err := normalizeImgFormat(req.Format)
	if err != nil {
		return nil, err
	}
	pdfBytes, err := loadPdfBytes(req)
	if err != nil {
		return nil, err
	}

	pool, err := getPdfiumPool()
	if err != nil {
		return nil, err
	}
	instance, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		return nil, fmt.Errorf("获取PDFium实例失败:%s", err.Error())
	}
	defer instance.Close()

	doc, err := instance.OpenDocument(&requests.OpenDocument{File: &pdfBytes})
	if err != nil {
		return nil, fmt.Errorf("打开PDF失败:%s", err.Error())
	}
	defer instance.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})

	pageCountResp, err := instance.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil {
		return nil, fmt.Errorf("读取PDF页数失败:%s", err.Error())
	}
	pages, err := parsePageRanges(req.PageRanges, pageCountResp.PageCount)
	if err != nil {
		return nil, err
	}

	dpi := normalizeDpi(req.Dpi)
	quality := normalizeQuality(req.Quality)
	files := make([]string, 0, len(pages))
	for _, pageIndex := range pages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		pageRender, err := instance.RenderPageInDPI(&requests.RenderPageInDPI{
			DPI:        dpi,
			RenderForm: true,
			Document:   &doc.Document,
			Page: requests.Page{
				ByIndex: &requests.PageByIndex{
					Document: doc.Document,
					Index:    pageIndex,
				},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("渲染第%d页失败:%s", pageIndex+1, err.Error())
		}
		img := pageRender.Result.Image
		if img == nil {
			pageRender.Cleanup()
			return nil, fmt.Errorf("渲染第%d页结果为空", pageIndex+1)
		}
		encoded, err := encodeImage(img, format, quality)
		pageRender.Cleanup()
		if err != nil {
			return nil, fmt.Errorf("编码第%d页失败:%s", pageIndex+1, err.Error())
		}
		fileName := createFile(format)
		if _, err := ntools.GetFileDirExt().WriteFile(fileName, &encoded, false); err != nil {
			return nil, fmt.Errorf("保存第%d页失败:%s", pageIndex+1, err.Error())
		}
		files = append(files, fileName)
	}
	return files, nil
}

func getPdfiumPool() (pdfium.Pool, error) {
	pdfiumOnce.Do(func() {
		slog.Info("开始初始化PDFium")
		pdfiumPool, pdfiumErr = webassembly.Init(webassembly.Config{
			MinIdle:  0,
			MaxIdle:  1,
			MaxTotal: 2,
		})
		if pdfiumErr != nil {
			slog.Error("初始化PDFium失败", "err", pdfiumErr)
			return
		}
		slog.Info("PDFium初始化完成")
	})
	if pdfiumErr != nil {
		return nil, fmt.Errorf("初始化PDFium失败:%s", pdfiumErr.Error())
	}
	return pdfiumPool, nil
}

func loadPdfBytes(req *models.Pdf2ImgReq) ([]byte, error) {
	var data []byte
	var err error
	if strings.TrimSpace(req.PdfBase64) != "" {
		data, err = decodePdfBase64(req.PdfBase64)
	} else if strings.TrimSpace(req.PdfUrl) != "" {
		data, err = readPdfUrl(strings.TrimSpace(req.PdfUrl))
	} else {
		return nil, fmt.Errorf("pdfUrl和pdfBase64至少填一个")
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("PDF内容为空")
	}
	if len(data) > maxPdfBytes {
		return nil, fmt.Errorf("PDF超过80MB")
	}
	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}
	if !bytes.Contains(head, []byte("%PDF")) {
		return nil, fmt.Errorf("内容不是PDF")
	}
	return data, nil
}

func decodePdfBase64(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "data:") {
		if i := strings.Index(s, ","); i >= 0 {
			s = s[i+1:]
		}
	}
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, s)
	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.URLEncoding,
		base64.RawStdEncoding,
		base64.RawURLEncoding,
	}
	var lastErr error
	for _, enc := range encodings {
		data, err := enc.DecodeString(s)
		if err == nil {
			return data, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("pdfBase64无法解码:%s", lastErr.Error())
}

func readPdfUrl(pdfUrl string) ([]byte, error) {
	if strings.HasPrefix(pdfUrl, "http://") || strings.HasPrefix(pdfUrl, "https://") {
		return downloadPdf(pdfUrl)
	}
	path := pdfUrl
	if strings.HasPrefix(path, "file://") {
		u, err := url.Parse(path)
		if err != nil {
			return nil, fmt.Errorf("PDF路径无效:%s", err.Error())
		}
		path = u.Path
		if runtime.GOOS == "windows" && strings.HasPrefix(path, "/") && len(path) > 2 && path[2] == ':' {
			path = path[1:]
		}
	}
	data, err := ntools.GetFileDirExt().ReadFileByte(path)
	if err != nil {
		return nil, fmt.Errorf("读取PDF失败:%s", err.Error())
	}
	return data, nil
}

func downloadPdf(pdfUrl string) ([]byte, error) {
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(pdfUrl)
	if err != nil {
		return nil, fmt.Errorf("下载PDF失败:%s", err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("下载PDF失败:HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPdfBytes+1))
	if err != nil {
		return nil, fmt.Errorf("下载PDF失败:%s", err.Error())
	}
	return data, nil
}

func encodeImage(img image.Image, format string, quality int) ([]byte, error) {
	var buf bytes.Buffer
	var err error
	if format == "jpg" {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
	} else {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func normalizeDpi(dpi int) int {
	if dpi <= 0 {
		return defaultPdfDpi
	}
	if dpi > maxPdfDpi {
		return maxPdfDpi
	}
	return dpi
}
