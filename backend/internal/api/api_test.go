package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func upload(t *testing.T, h http.Handler, files map[string][]byte) (int, map[string]any) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for n, d := range files {
		fw, _ := w.CreateFormFile("files", n)
		_, _ = fw.Write(d)
	}
	_ = w.Close()
	req := httptest.NewRequest("POST", "/api/analyze", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestAPI(t *testing.T) {
	s := New(Config{Version: "test", PerMinute: 5}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := s.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/sample", nil))
	var sample map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &sample) != nil || len(sample["sources"].(map[string]any)) != 28 {
		t.Fatalf("sample: %d", rec.Code)
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("falta CSP")
	}

	// ZIP con rutas maliciosas y basura de macOS.
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	add := func(n, s string) { f, _ := zw.Create(n); _, _ = f.Write([]byte(s)) }
	add("../../etc/A.NSP", "DEFINE DATA LOCAL\nEND-DEFINE\nCALLNAT 'B' #X\nEND\n")
	add("lib/B.NSN", "DEFINE DATA PARAMETER\n1 #X (N2)\nEND-DEFINE\nEND\n")
	add("__MACOSX/._A.NSP", "x")
	add("LEEME.txt", "no es fuente")
	_ = zw.Close()
	code, out := upload(t, h, map[string][]byte{"fuentes.zip": zb.Bytes()})
	if code != 200 {
		t.Fatalf("analyze zip: %d %v", code, out)
	}
	srcs := out["sources"].(map[string]any)
	if _, ok := srcs["etc/A.NSP"]; !ok || len(out["components"].([]any)) != 2 {
		t.Errorf("zip: sources=%v", srcs)
	}
	if w := out["warnings"].([]any); len(w) != 1 || !strings.Contains(w[0].(string), "LEEME.txt") {
		t.Errorf("warnings = %v", w)
	}

	if code, _ := upload(t, h, map[string][]byte{"x.txt": []byte("hola")}); code != 422 {
		t.Errorf("sin fuentes: %d", code)
	}
	if code, _ := upload(t, h, map[string][]byte{"roto.zip": []byte("no zip")}); code != 400 {
		t.Errorf("zip roto: %d", code)
	}
	// Límite por minuto (5): ya van 3.
	upload(t, h, map[string][]byte{"A.NSP": []byte("END\n")})
	upload(t, h, map[string][]byte{"A.NSP": []byte("END\n")})
	if code, _ := upload(t, h, map[string][]byte{"A.NSP": []byte("END\n")}); code != 429 {
		t.Errorf("rate limit: %d", code)
	}
}
