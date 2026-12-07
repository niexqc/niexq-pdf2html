package svc

import (
	"context"
	"errors"
	"fmt"
	"math"
	"niexq-html2pdf/models"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const (
	defaultImgWidth  int64 = 816
	defaultImgHeight int64 = 1056
	maxImgWidth      int64 = 7680
	maxImgHeight     int64 = 16384
)

var errEmptyShot = errors.New("截图结果为空")

func capturePage(urlstr string, imgReq *models.BaseImgReq, format string) chromedp.Action[[]byte] {
	width, height := normalizeViewport(imgReq.Width, imgReq.Height)
	scale := normalizeScale(imgReq.Scale)
	quality := int64(normalizeQuality(imgReq.Quality))
	return func(ctx context.Context, t *chromedp.Target) ([]byte, error) {
		if _, err := viewportAction(width, height, scale)(ctx, t); err != nil {
			return nil, err
		}
		if _, err := chromedp.Navigate(urlstr)(ctx, t); err != nil {
			return nil, err
		}
		if _, err := chromedp.WaitReady(chromedp.CSS("body"))(ctx, t); err != nil {
			return nil, err
		}
		if err := waitPageReady(ctx, t); err != nil {
			return nil, err
		}
		if !imgReq.ViewportOnly {
			size, err := chromedp.Evaluate[[]float64](contentSizeJS)(ctx, t)
			if err != nil {
				return nil, err
			}
			if len(size) < 2 {
				return nil, fmt.Errorf("读取页面尺寸失败")
			}
			pageWidth := int64(math.Ceil(size[0]))
			pageHeight := int64(math.Ceil(size[1]))
			if pageWidth < width {
				pageWidth = width
			}
			if pageHeight < height {
				pageHeight = height
			}
			if pageWidth > maxImgWidth || pageHeight > maxImgHeight || float64(pageHeight)*scale > float64(maxImgHeight) {
				return nil, fmt.Errorf("页面尺寸 %dx%d、缩放 %.2f 超过上限 %dx%d", pageWidth, pageHeight, scale, maxImgWidth, maxImgHeight)
			}
			if _, err := viewportAction(pageWidth, pageHeight, scale)(ctx, t); err != nil {
				return nil, err
			}
			if _, err := chromedp.Sleep(200*time.Millisecond)(ctx, t); err != nil {
				return nil, err
			}
		}
		fromSurface := true
		beyond := true
		params := page.CaptureScreenshotParams{
			Format:                page.CaptureScreenshotFormatPng,
			FromSurface:           &fromSurface,
			CaptureBeyondViewport: &beyond,
		}
		if format == "jpg" {
			params.Format = page.CaptureScreenshotFormatJpeg
			params.Quality = &quality
		}
		res, err := cdp.Call(ctx, t, page.CaptureScreenshot, params)
		if err != nil {
			return nil, err
		}
		return res.Data, nil
	}
}

const contentSizeJS = `(() => {
	const el = document.documentElement || {};
	const body = document.body || {};
	const width = Math.max(el.scrollWidth || 0, body.scrollWidth || 0, el.clientWidth || 0);
	const height = Math.max(el.scrollHeight || 0, body.scrollHeight || 0, el.clientHeight || 0);
	return [width, height];
})()`

func waitPageReady(ctx context.Context, t *chromedp.Target) error {
	_, err := chromedp.Evaluate[bool](waitPageReadyJS, chromedp.EvalAwaitPromise)(ctx, t)
	return err
}

const waitPageReadyJS = `(async () => {
	if (document.readyState !== "complete") {
		await new Promise(resolve => window.addEventListener("load", resolve, { once: true }));
	}
	if (document.fonts && document.fonts.ready) {
		await document.fonts.ready;
	}
	const imgs = Array.from(document.images || []);
	await Promise.all(imgs.map(img => {
		if (img.complete) {
			return;
		}
		return new Promise(resolve => {
			img.addEventListener("load", resolve, { once: true });
			img.addEventListener("error", resolve, { once: true });
		});
	}));
	return true;
})()`

func viewportAction(width, height int64, scale float64) chromedp.Action[chromedp.Void] {
	opts := []chromedp.EmulateViewportOption{chromedp.EmulateScale(scale)}
	if width > height {
		opts = append(opts, chromedp.EmulateLandscape)
	} else {
		opts = append(opts, chromedp.EmulatePortrait)
	}
	return chromedp.EmulateViewport(width, height, opts...)
}

func normalizeImgFormat(format string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "png":
		return "png", nil
	case "jpg", "jpeg":
		return "jpg", nil
	default:
		return "", fmt.Errorf("format只支持png、jpg")
	}
}

func normalizeQuality(quality int64) int {
	if quality <= 0 {
		return 90
	}
	if quality > 100 {
		return 100
	}
	return int(quality)
}

func normalizeScale(scale float64) float64 {
	if scale <= 0 {
		return 1
	}
	if scale > 2 {
		return 2
	}
	return scale
}

func normalizeViewport(width, height int64) (int64, int64) {
	if width <= 0 {
		width = defaultImgWidth
	}
	if height <= 0 {
		height = defaultImgHeight
	}
	if width > maxImgWidth {
		width = maxImgWidth
	}
	if height > maxImgHeight {
		height = maxImgHeight
	}
	return width, height
}
