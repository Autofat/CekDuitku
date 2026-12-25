// Package api berisi lapisan HTTP (Gin): router, middleware, dan handler tipis.
package api

import (
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"cekduitku/internal/auth"
)

type server struct {
	db        *sql.DB
	limiter   *limiter
	failDelay time.Duration // jeda setelah login gagal
}

// New membuat router. Mode Gin (release) diatur oleh pemanggil.
// webFS berisi file frontend yang disajikan untuk path selain /api/; nil berarti tanpa frontend (tes).
func New(db *sql.DB, failDelay time.Duration, webFS fs.FS) *gin.Engine {
	s := &server{db: db, limiter: &limiter{m: map[string]attempt{}}, failDelay: failDelay}

	r := gin.New()
	// cloudflared tersambung dari localhost; hanya dari sana header CF-Connecting-IP dipercaya.
	if err := r.SetTrustedProxies([]string{"127.0.0.1"}); err != nil {
		panic(err) // daftar tetap di atas; hanya gagal jika kode salah
	}
	r.RemoteIPHeaders = []string{"CF-Connecting-IP"}
	// gin.Recovery() bawaan menulis header request (termasuk cookie sesi) ke log, jadi diganti.
	r.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, err any) {
		slog.Error("panic di handler", "err", err)
		fail(c, http.StatusInternalServerError, "terjadi kesalahan")
	}))
	r.Use(logRequests, secureHeaders, csrf, limitBody)

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	r.POST("/api/login", s.login)

	a := r.Group("/api", s.requireSession)
	a.POST("/logout", s.logout)
	a.GET("/expenses", s.listExpenses)
	a.POST("/expenses", s.createExpense)
	a.GET("/expenses/:id", s.getExpense)
	a.PUT("/expenses/:id", s.updateExpense)
	a.DELETE("/expenses/:id", s.deleteExpense)
	a.GET("/categories", s.listCategories)
	a.POST("/categories", s.createCategory)
	a.PUT("/categories/:key", s.updateCategory)
	a.DELETE("/categories/:key", s.deleteCategory)
	a.GET("/summary", s.summary)
	a.GET("/summary/daily", s.summaryDaily)
	a.GET("/summary/weekly", s.summaryWeekly)
	a.GET("/summary/merchants", s.summaryMerchants)
	a.GET("/settings", s.getSettings)
	a.PUT("/settings", s.putSettings)

	files := http.FileServerFS(webFS)
	r.NoRoute(func(c *gin.Context) {
		get := c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead
		if webFS == nil || !get || strings.HasPrefix(c.Request.URL.Path, "/api/") {
			fail(c, http.StatusNotFound, "tidak ditemukan")
			return
		}
		files.ServeHTTP(c.Writer, c.Request)
	})
	return r
}

func fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}

// serverError mencatat detail ke log dan hanya mengirim pesan umum ke klien.
func serverError(c *gin.Context, err error) {
	slog.Error("error internal", "err", err)
	fail(c, http.StatusInternalServerError, "terjadi kesalahan, coba lagi")
}

// logRequests hanya mencatat metode, path tanpa query, status, dan durasi.
func logRequests(c *gin.Context) {
	start := time.Now()
	c.Next()
	slog.Info("request", "method", c.Request.Method, "path", c.Request.URL.Path,
		"status", c.Writer.Status(), "dur", time.Since(start))
}

func secureHeaders(c *gin.Context) {
	h := c.Writer.Header()
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
}

// csrf: browser selalu mengirim Origin pada request yang mengubah data. Jika ada, harus sama dengan Host.
// Cookie SameSite=Strict sudah menutup sebagian besar kasus; ini lapisan kedua.
func csrf(c *gin.Context) {
	switch c.Request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return
	}
	if o := c.GetHeader("Origin"); o != "" {
		u, err := url.Parse(o)
		if err != nil || u.Host != c.Request.Host {
			fail(c, http.StatusForbidden, "permintaan ditolak")
		}
	}
}

func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
}

func (s *server) requireSession(c *gin.Context) {
	token, err := c.Cookie(cookieName)
	if err != nil {
		fail(c, http.StatusUnauthorized, "silakan masuk dulu")
		return
	}
	if err := auth.CheckSession(c.Request.Context(), s.db, token); err != nil {
		if errors.Is(err, auth.ErrInvalid) {
			fail(c, http.StatusUnauthorized, "sesi berakhir, silakan masuk lagi")
			return
		}
		serverError(c, err)
	}
}

// limiter membatasi percobaan login gagal per IP. Disimpan di memori dan hilang saat restart;
// cukup untuk satu pengguna di belakang Cloudflare Access.
type limiter struct {
	mu sync.Mutex
	m  map[string]attempt
}

type attempt struct {
	n     int
	since time.Time
}

const (
	maxFails = 5
	window   = 15 * time.Minute
)

func (l *limiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.m[ip]
	if ok && time.Since(a.since) > window {
		delete(l.m, ip)
		return true
	}
	return a.n < maxFails
}

func (l *limiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.m[ip]
	if a.n == 0 || time.Since(a.since) > window {
		a = attempt{since: time.Now()}
	}
	a.n++
	l.m[ip] = a
}

func (l *limiter) reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, ip)
}
