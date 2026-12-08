// Package api expone el radar por HTTP y sirve el frontend.
package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/facundogirardi/modernization-radar/internal/radar"
	"github.com/facundogirardi/modernization-radar/internal/samples"
)

// Límites de entrada: el servicio es público y corre en la capa gratuita.
const (
	maxUpload      = 20 << 20 // cuerpo del pedido
	maxFiles       = 3000
	maxFileSize    = 2 << 20
	maxTotalSize   = 40 << 20 // descomprimido
	maxSourcesSize = 4 << 20  // fuentes que se devuelven para verlos en el navegador
)

// Config configura el servidor.
type Config struct {
	StaticDir string
	Version   string
	PerMinute int // análisis por minuto por IP
}

// Server es el servidor HTTP.
type Server struct {
	cfg    Config
	log    *slog.Logger
	sample []byte
	mu     sync.Mutex
	hits   map[string][]time.Time
}

// New crea el servidor y precalcula el ejemplo.
func New(cfg Config, log *slog.Logger) *Server {
	if cfg.PerMinute <= 0 {
		cfg.PerMinute = 20
	}
	s := &Server{cfg: cfg, log: log, hits: map[string][]time.Time{}}
	files := samples.Banco()
	r := radar.Analyze(files)
	r.Sources = sources(files)
	s.sample, _ = json.Marshal(r)
	return s
}

// Handler devuelve el mux con middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok", "version": s.cfg.Version})
	})
	mux.HandleFunc("GET /api/sample", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(s.sample)
	})
	mux.HandleFunc("POST /api/analyze", s.analyze)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { writeErr(w, 404, "ruta inexistente") })
	if s.cfg.StaticDir != "" {
		mux.Handle("/", spa(s.cfg.StaticDir))
	}
	return s.headers(s.logging(mux))
}

func (s *Server) analyze(w http.ResponseWriter, r *http.Request) {
	if !s.allow(clientIP(r)) {
		w.Header().Set("Retry-After", "60")
		writeErr(w, 429, "demasiados análisis seguidos: probá de nuevo en un minuto")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeErr(w, 413, fmt.Sprintf("no se pudo leer la subida (máximo %d MB)", maxUpload>>20))
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	var files []radar.File
	total := 0
	var skipped []string
	for _, fh := range r.MultipartForm.File["files"] {
		f, err := fh.Open()
		if err != nil {
			writeErr(w, 400, "archivo ilegible: "+fh.Filename)
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, maxUpload+1))
		_ = f.Close()
		if err != nil {
			writeErr(w, 400, "archivo ilegible: "+fh.Filename)
			return
		}
		name := cleanName(fh.Filename)
		if strings.EqualFold(path.Ext(name), ".zip") {
			got, sk, err := unzip(data, &total)
			if err != nil {
				writeErr(w, 400, err.Error())
				return
			}
			files = append(files, got...)
			skipped = append(skipped, sk...)
			continue
		}
		if len(data) > maxFileSize {
			skipped = append(skipped, name+": supera 2 MB, se ignora")
			continue
		}
		total += len(data)
		files = append(files, radar.File{Name: name, Data: data})
	}
	if len(files) > maxFiles {
		writeErr(w, 400, fmt.Sprintf("demasiados archivos (máximo %d)", maxFiles))
		return
	}
	if total > maxTotalSize {
		writeErr(w, 400, fmt.Sprintf("el total supera %d MB", maxTotalSize>>20))
		return
	}
	if len(files) == 0 {
		writeErr(w, 400, "no llegó ningún archivo: subí fuentes Natural, COBOL o JCL, o un ZIP con ellos")
		return
	}
	start := time.Now()
	rep := radar.Analyze(files)
	rep.Warnings = append(skipped, rep.Warnings...)
	if rep.Summary.Components == 0 {
		writeErr(w, 422, "no se reconoció ningún fuente Natural, COBOL ni JCL")
		return
	}
	if total <= maxSourcesSize {
		rep.Sources = sources(files)
	}
	s.log.Info("análisis", "archivos", len(files), "componentes", rep.Summary.Components, "ms", time.Since(start).Milliseconds())
	writeJSON(w, 200, rep)
}

func sources(files []radar.File) map[string]string {
	m := make(map[string]string, len(files))
	for _, f := range files {
		if bytes.IndexByte(f.Data, 0) < 0 {
			m[f.Name] = string(f.Data)
		}
	}
	return m
}

func unzip(data []byte, total *int) ([]radar.File, []string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, errors.New("el ZIP está dañado o no es un ZIP")
	}
	var out []radar.File
	var skipped []string
	for _, f := range zr.File {
		name := cleanName(f.Name)
		base := path.Base(name)
		if f.FileInfo().IsDir() || strings.HasPrefix(name, "__MACOSX/") || strings.HasPrefix(base, ".") {
			continue
		}
		if len(out) >= maxFiles {
			return nil, nil, fmt.Errorf("el ZIP tiene más de %d archivos", maxFiles)
		}
		if f.UncompressedSize64 > maxFileSize {
			skipped = append(skipped, name+": supera 2 MB, se ignora")
			continue
		}
		rc, err := f.Open()
		if err != nil {
			skipped = append(skipped, name+": no se pudo leer")
			continue
		}
		b, err := io.ReadAll(io.LimitReader(rc, maxFileSize+1))
		_ = rc.Close()
		if err != nil || len(b) > maxFileSize {
			skipped = append(skipped, name+": no se pudo leer")
			continue
		}
		*total += len(b)
		if *total > maxTotalSize {
			return nil, nil, fmt.Errorf("el ZIP descomprimido supera %d MB", maxTotalSize>>20)
		}
		out = append(out, radar.File{Name: name, Data: b})
	}
	return out, skipped, nil
}

// cleanName normaliza la ruta del archivo y evita rutas absolutas o con "..".
func cleanName(n string) string {
	n = strings.ReplaceAll(n, `\`, "/")
	n = path.Clean("/" + n)
	return strings.TrimPrefix(n, "/")
}

func (s *Server) allow(ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	cut := now.Add(-time.Minute)
	h := s.hits[ip][:0]
	for _, t := range s.hits[ip] {
		if t.After(cut) {
			h = append(h, t)
		}
	}
	if len(s.hits) > 10000 { // memoria acotada
		s.hits = map[string][]time.Time{}
	}
	if len(h) >= s.cfg.PerMinute {
		s.hits[ip] = h
		return false
	}
	s.hits[ip] = append(h, now)
	return true
}

func clientIP(r *http.Request) string {
	// Cloud Run agrega la IP real al final de X-Forwarded-For.
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		if r.Header.Get("X-Forwarded-Proto") == "https" {
			h.Set("Strict-Transport-Security", "max-age=63072000")
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, code: 200}
		next.ServeHTTP(sw, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			s.log.Info("req", "method", r.Method, "path", r.URL.Path, "status", sw.code, "ms", time.Since(start).Milliseconds())
		}
	})
}

// spa sirve archivos estáticos y devuelve index.html para cualquier otra ruta.
func spa(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		fs.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
