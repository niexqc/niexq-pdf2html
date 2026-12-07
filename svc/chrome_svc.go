package svc

import (
	"context"
	"log/slog"
	"niexq-html2pdf/models"
	"sync"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/niexqc/nlibs/ntools"
)

type chromeRunner struct {
	ctx   context.Context
	once  sync.Once
	err   error
	start func()
}

func newChromeRunner(execPath string) *chromeRunner {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.DisableGPU,
		chromedp.Headless,
		chromedp.NoSandbox,
		chromedp.Flag("hide-scrollbars", true),
	)
	if execPath != "" {
		slog.Info("配置了Chrome的路径为:" + execPath)
		opts = append(opts, chromedp.ExecPath(execPath))
	} else {
		slog.Info("使用默认安装的Chrome路径")
	}
	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	// 浏览器绑在这个长期 context 上。0.24 里，第一次 Run 用的 context 结束就会关掉浏览器。
	browserCtx, _ := chromedp.NewContext(allocCtx)
	runner := &chromeRunner{ctx: browserCtx}
	runner.start = func() {
		runner.err = chromedp.Do(browserCtx)
		if runner.err != nil {
			slog.Error("启动Chrome失败", "err", runner.err)
		}
	}
	return runner
}

func (c *chromeRunner) ensure() error {
	c.once.Do(c.start)
	return c.err
}

func (c *chromeRunner) printUrl(urlstr string, pdfReq *models.BasePdfReq, createFile func(string) string) (string, error) {
	slog.Info("开始转换：" + urlstr)
	if err := c.ensure(); err != nil {
		return "", err
	}
	tabCtx, cancel := chromedp.NewContext(c.ctx)
	defer cancel()
	buf, err := chromedp.Run(tabCtx, printToPdf(urlstr, pdfReq))
	if err != nil {
		return "", err
	}
	fileName := createFile("pdf")
	if _, err := ntools.GetFileDirExt().WriteFile(fileName, &buf, false); err != nil {
		return "", err
	}
	return fileName, nil
}

func printToPdf(urlstr string, pdfReq *models.BasePdfReq) chromedp.Action[[]byte] {
	landscape := pdfReq.Landscape
	header := pdfReq.DisplayHeaderFooter
	background := pdfReq.PrintBackground
	top, bottom := pdfReq.MarginTop, pdfReq.MarginBottom
	left, right := pdfReq.MarginLeft, pdfReq.MarginRight
	return func(ctx context.Context, t *chromedp.Target) ([]byte, error) {
		if _, err := chromedp.Navigate(urlstr)(ctx, t); err != nil {
			return nil, err
		}
		return chromedp.PrintToPDF(func(p *page.PrintToPDFParams) {
			p.Landscape = &landscape
			p.DisplayHeaderFooter = &header
			p.PrintBackground = &background
			p.PaperWidth = pdfReq.PaperWidth
			p.PaperHeight = pdfReq.PaperHeight
			p.MarginTop = &top
			p.MarginBottom = &bottom
			p.MarginLeft = &left
			p.MarginRight = &right
			p.PageRanges = pdfReq.PageRanges
		})(ctx, t)
	}
}

func (c *chromeRunner) captureUrl(urlstr string, imgReq *models.BaseImgReq, createFile func(string) string) (string, error) {
	format, err := normalizeImgFormat(imgReq.Format)
	if err != nil {
		return "", err
	}
	slog.Info("开始截图：" + urlstr)
	if err := c.ensure(); err != nil {
		return "", err
	}
	tabCtx, cancel := chromedp.NewContext(c.ctx)
	defer cancel()
	runCtx, cancelTimeout := context.WithTimeout(tabCtx, 60*time.Second)
	defer cancelTimeout()
	buf, err := chromedp.Run(runCtx, capturePage(urlstr, imgReq, format))
	if err != nil {
		return "", err
	}
	if len(buf) == 0 {
		return "", errEmptyShot
	}
	fileName := createFile(format)
	if _, err := ntools.GetFileDirExt().WriteFile(fileName, &buf, false); err != nil {
		return "", err
	}
	return fileName, nil
}
