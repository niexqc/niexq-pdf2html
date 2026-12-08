package bootstrap

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"niexq-html2pdf/conf"
	"os"
	"strings"
	"testing"
)

func TestHtml2PdfAndImgRoutes(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(wd) })

	appConf := &conf.AppConf{}
	conf.ApplyDefault(appConf)
	appConf.Server.AppName = "niexq-html2pdf"
	appConf.Server.GinReleaseMode = true
	appConf.ChromeConf.Pdfdir = "pdfdir"

	app := NewApp(appConf)
	app.NginConfRouter(appConf)

	html := `<!DOCTYPE html><html><body><h1>hi</h1></body></html>`
	pdfBody := `{"htmlTxt":"` + html + `","printBackground":true,"paperWidth":8.5,"paperHeight":11,"marginTop":0,"marginBottom":0,"marginLeft":0,"marginRight":0}`
	pdfResp := postJSON(t, app, "/niexq-html2pdf/pub/html2Pdf.do", pdfBody)
	if pdfResp.Code != 0 {
		t.Fatalf("html2Pdf code=%d msg=%s", pdfResp.Code, pdfResp.Msg)
	}
	pdfPath, ok := pdfResp.Data.(string)
	if !ok || !strings.HasPrefix(pdfPath, "pdfdir/") || !strings.HasSuffix(pdfPath, ".pdf") {
		t.Fatalf("pdf data=%v", pdfResp.Data)
	}
	pdfBytes := getRaw(t, app, "/"+pdfPath)
	if !strings.HasPrefix(string(pdfBytes), "%PDF") {
		t.Fatal("downloaded file is not pdf")
	}

	imgBody := `{"htmlTxt":"` + html + `","format":"png","viewportOnly":true,"width":400,"height":200}`
	imgResp := postJSON(t, app, "/niexq-html2pdf/pub/html2Img.do", imgBody)
	if imgResp.Code != 0 {
		t.Fatalf("html2Img code=%d msg=%s", imgResp.Code, imgResp.Msg)
	}
	imgPath, ok := imgResp.Data.(string)
	if !ok || !strings.HasSuffix(imgPath, ".png") {
		t.Fatalf("img data=%v", imgResp.Data)
	}

	bad := postJSON(t, app, "/niexq-html2pdf/pub/html2Pdf.do", `{}`)
	if bad.Code == 0 {
		t.Fatal("missing htmlTxt should fail")
	}
}

func TestDebugPage(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(wd) })

	appConf := &conf.AppConf{}
	conf.ApplyDefault(appConf)
	appConf.Server.AppName = "niexq-html2pdf"
	appConf.Server.GinReleaseMode = true

	app := NewApp(appConf)
	app.NginConfRouter(appConf)

	body := string(getRaw(t, app, "/niexq-html2pdf/"))
	for _, want := range []string{"接口调试", "url2Pdf.do", "html2Pdf.do", "url2Img.do", "html2Img.do", "pdf2Img.do"} {
		if !strings.Contains(body, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	if !strings.Contains(body, "<title>接口调试</title>") {
		t.Fatal("debug page title missing")
	}

	index := string(getRaw(t, app, "/niexq-html2pdf/index.html"))
	if !strings.Contains(index, "pdf2Img.do") {
		t.Fatal("index.html is not the debug page")
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	app.Ngin.GinEngine.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("root status=%d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/niexq-html2pdf/" {
		t.Fatalf("location=%s", loc)
	}
}

type apiResp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func postJSON(t *testing.T, app *App, path, body string) apiResp {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.Ngin.GinEngine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s status=%d body=%s", path, rec.Code, rec.Body.String())
	}
	var resp apiResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func getRaw(t *testing.T, app *App, path string) []byte {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	app.Ngin.GinEngine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get %s status=%d", path, rec.Code)
	}
	data, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
