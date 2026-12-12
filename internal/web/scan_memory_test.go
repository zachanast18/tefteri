package web

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOverlappingScanRejectedBeforeDecoding(t *testing.T) {
	srv, _, _ := newTestApp(t, "missing-tesseract")
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	client := loginClient(t, ts)
	page, err := client.Get(ts.URL + "/scan")
	if err != nil {
		t.Fatal(err)
	}
	html, _ := io.ReadAll(page.Body)
	page.Body.Close()
	csrf := extractCSRF(t, string(html))
	upload := func() *http.Response {
		t.Helper()
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("csrf_token", csrf)
		file, _ := mw.CreateFormFile("receipt", "invalid.jpg")
		_, _ = file.Write([]byte("invalid image: must never be decoded while busy"))
		_ = mw.Close()
		resp, err := client.Post(ts.URL+"/scan", mw.FormDataContentType(), &buf)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	srv.scanSlots <- struct{}{}
	resp := upload()
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	<-srv.scanSlots
	if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") != "5" || !strings.Contains(string(body), "Another receipt is being scanned") {
		t.Fatalf("busy scan status=%d body=%s", resp.StatusCode, body)
	}
	// A failed image decode releases the slot so the next scan can proceed.
	resp = upload()
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || len(srv.scanSlots) != 0 {
		t.Fatalf("failed image left slot occupied: status=%d slots=%d", resp.StatusCode, len(srv.scanSlots))
	}
}
