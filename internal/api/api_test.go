package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"cekduitku/internal/auth"
	"cekduitku/internal/store"
)

type env struct {
	t      *testing.T
	router *gin.Engine
	cookie string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := auth.CreateUser(context.Background(), db, "tester", "rahasia-uji-123"); err != nil {
		t.Fatal(err)
	}
	return &env{t: t, router: New(db, 0, nil)}
}

func (e *env) do(method, path, body string, hdr ...string) *httptest.ResponseRecorder {
	e.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if e.cookie != "" {
		req.Header.Set("Cookie", e.cookie)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func (e *env) login() {
	e.t.Helper()
	w := e.do("POST", "/api/login", `{"username":"tester","password":"rahasia-uji-123"}`)
	if w.Code != 200 {
		e.t.Fatalf("login = %d %s", w.Code, w.Body)
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == cookieName {
			if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode {
				e.t.Errorf("atribut cookie salah: %+v", c)
			}
			e.cookie = c.Name + "=" + c.Value
		}
	}
	if e.cookie == "" {
		e.t.Fatal("cookie sesi tidak ada")
	}
}

func TestHealthOpen(t *testing.T) {
	if w := newEnv(t).do("GET", "/health", ""); w.Code != 200 {
		t.Errorf("health = %d", w.Code)
	}
}

func TestAPIRequiresSession(t *testing.T) {
	e := newEnv(t)
	for _, r := range []struct{ method, path string }{
		{"POST", "/api/logout"},
		{"GET", "/api/expenses"},
		{"POST", "/api/expenses"},
		{"GET", "/api/expenses/1"},
		{"PUT", "/api/expenses/1"},
		{"DELETE", "/api/expenses/1"},
		{"GET", "/api/categories"},
		{"POST", "/api/categories"},
		{"PUT", "/api/categories/makan"},
		{"DELETE", "/api/categories/makan"},
		{"GET", "/api/summary"},
		{"GET", "/api/summary/daily"},
		{"GET", "/api/summary/weekly"},
		{"GET", "/api/summary/merchants"},
		{"GET", "/api/settings"},
		{"PUT", "/api/settings"},
	} {
		if w := e.do(r.method, r.path, `{}`); w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s tanpa login = %d, mau 401", r.method, r.path, w.Code)
		}
	}
	if w := e.do("GET", "/api/expenses", "", "Cookie", "session=palsu"); w.Code != http.StatusUnauthorized {
		t.Errorf("sesi palsu = %d, mau 401", w.Code)
	}
}

func TestLoginFailureAndRateLimit(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < maxFails; i++ {
		if w := e.do("POST", "/api/login", `{"username":"tester","password":"salah-salah"}`); w.Code != 401 {
			t.Fatalf("login salah #%d = %d", i, w.Code)
		}
	}
	// Setelah batas, password yang benar pun ditolak sementara.
	if w := e.do("POST", "/api/login", `{"username":"tester","password":"rahasia-uji-123"}`); w.Code != http.StatusTooManyRequests {
		t.Errorf("setelah %d gagal = %d, mau 429", maxFails, w.Code)
	}
}

func TestLoginUnknownUser(t *testing.T) {
	e := newEnv(t)
	if w := e.do("POST", "/api/login", `{"username":"hantu","password":"rahasia-uji-123"}`); w.Code != 401 {
		t.Errorf("user tak dikenal = %d", w.Code)
	}
}

func TestLogoutEndsSession(t *testing.T) {
	e := newEnv(t)
	e.login()
	if w := e.do("POST", "/api/logout", ""); w.Code != 204 {
		t.Fatalf("logout = %d", w.Code)
	}
	if w := e.do("GET", "/api/expenses", ""); w.Code != 401 {
		t.Errorf("setelah logout = %d, mau 401", w.Code)
	}
}

func TestCSRFOrigin(t *testing.T) {
	e := newEnv(t)
	e.login()
	body := `{"amount_idr":1000,"direction":"out","category":"makan"}`
	if w := e.do("POST", "/api/expenses", body, "Origin", "https://jahat.example"); w.Code != 403 {
		t.Errorf("origin asing = %d, mau 403", w.Code)
	}
	if w := e.do("POST", "/api/expenses", body, "Origin", "http://example.com"); w.Code != 201 { // httptest Host = example.com
		t.Errorf("origin sama = %d, mau 201", w.Code)
	}
}

func TestExpenseFlow(t *testing.T) {
	e := newEnv(t)
	e.login()

	bad := []string{
		`{}`,
		`{"amount_idr":0,"direction":"out","category":"makan"}`,
		`{"amount_idr":-5,"direction":"out","category":"makan"}`,
		`{"amount_idr":1.5,"direction":"out","category":"makan"}`,
		`{"amount_idr":100,"direction":"out","category":"gaji"}`,
		`{"amount_idr":100,"direction":"out","category":"makan","occurred_at":"1990-01-01T00:00:00Z"}`,
		`bukan json`,
	}
	for _, b := range bad {
		if w := e.do("POST", "/api/expenses", b); w.Code != 400 {
			t.Errorf("body %q = %d, mau 400", b, w.Code)
		}
	}

	w := e.do("POST", "/api/expenses", `{"amount_idr":25000,"direction":"out","category":"makan","merchant":"  Warung  ","note":"siang"}`)
	if w.Code != 201 {
		t.Fatalf("buat = %d %s", w.Code, w.Body)
	}
	var created struct {
		ID         int64  `json:"id"`
		Merchant   string `json:"merchant"`
		OccurredAt string `json:"occurred_at"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)
	if created.ID == 0 || created.Merchant != "Warung" || created.OccurredAt == "" {
		t.Fatalf("hasil buat = %+v", created)
	}

	if w := e.do("GET", "/api/expenses", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"Warung"`) {
		t.Errorf("daftar = %d %s", w.Code, w.Body)
	}
	if w := e.do("GET", "/api/expenses?category=hiburan", ""); w.Body.String() != "[]" {
		t.Errorf("filter kategori kosong = %s, mau []", w.Body)
	}
	if w := e.do("GET", "/api/summary", ""); !strings.Contains(w.Body.String(), `"out":25000`) {
		t.Errorf("summary = %s", w.Body)
	}

	put := `{"amount_idr":30000,"direction":"out","category":"makan","occurred_at":"` + created.OccurredAt + `"}`
	if w := e.do("PUT", "/api/expenses/1", put); w.Code != 200 || !strings.Contains(w.Body.String(), `30000`) {
		t.Errorf("ubah = %d %s", w.Code, w.Body)
	}
	if w := e.do("PUT", "/api/expenses/1", `{"amount_idr":30000,"direction":"out","category":"makan"}`); w.Code != 400 {
		t.Errorf("ubah tanpa occurred_at = %d, mau 400", w.Code)
	}
	if w := e.do("PUT", "/api/expenses/999", put); w.Code != 404 {
		t.Errorf("ubah id tak ada = %d, mau 404", w.Code)
	}
	if w := e.do("GET", "/api/expenses/abc", ""); w.Code != 404 {
		t.Errorf("id bukan angka = %d, mau 404", w.Code)
	}
	if w := e.do("DELETE", "/api/expenses/1", ""); w.Code != 204 {
		t.Errorf("hapus = %d", w.Code)
	}
	if w := e.do("GET", "/api/expenses/1", ""); w.Code != 404 {
		t.Errorf("baca setelah hapus = %d, mau 404", w.Code)
	}
}

func TestCategoryFlow(t *testing.T) {
	e := newEnv(t)
	e.login()

	w := e.do("GET", "/api/categories", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"key":"makan","label":"Makan","direction":"out","color":"makan"`) {
		t.Fatalf("daftar = %d %s", w.Code, w.Body)
	}

	w = e.do("POST", "/api/categories", `{"label":"Kopi","direction":"out","color":"terakota"}`)
	if w.Code != 201 {
		t.Fatalf("tambah = %d %s", w.Code, w.Body)
	}
	var cat struct{ Key string }
	json.Unmarshal(w.Body.Bytes(), &cat)

	for _, b := range []string{`{}`, `{"label":"Kopi","direction":"out","color":"terakota"}`, `{"label":"X","direction":"out","color":"ungu"}`} {
		if w := e.do("POST", "/api/categories", b); w.Code != 400 {
			t.Errorf("tambah %s = %d, mau 400", b, w.Code)
		}
	}

	// Transaksi dengan kategori buatan sendiri
	body := `{"amount_idr":9000,"direction":"out","category":"` + cat.Key + `"}`
	if w := e.do("POST", "/api/expenses", body); w.Code != 201 {
		t.Fatalf("catat dengan kategori baru = %d %s", w.Code, w.Body)
	}
	if w := e.do("PUT", "/api/categories/"+cat.Key, `{"label":"Ngopi","color":"langit"}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"Ngopi"`) {
		t.Errorf("ubah = %d %s", w.Code, w.Body)
	}
	w = e.do("DELETE", "/api/categories/"+cat.Key, "")
	if w.Code != 400 || !strings.Contains(w.Body.String(), "masih dipakai 1 transaksi") {
		t.Errorf("hapus yang dipakai = %d %s", w.Code, w.Body)
	}
	if w := e.do("DELETE", "/api/categories/tidak-ada", ""); w.Code != 404 {
		t.Errorf("hapus tak ada = %d, mau 404", w.Code)
	}
	if w := e.do("PUT", "/api/categories/tidak-ada", `{"label":"X","color":"makan"}`); w.Code != 404 {
		t.Errorf("ubah tak ada = %d, mau 404", w.Code)
	}
	if w := e.do("DELETE", "/api/categories/hiburan", ""); w.Code != 204 {
		t.Errorf("hapus bawaan yang tidak dipakai = %d, mau 204", w.Code)
	}
	if w := e.do("POST", "/api/expenses", `{"amount_idr":1,"direction":"out","category":"hiburan"}`); w.Code != 400 {
		t.Errorf("catat ke kategori terhapus = %d, mau 400", w.Code)
	}
}

func TestSettingsAndCycleParam(t *testing.T) {
	e := newEnv(t)
	e.login()
	for _, b := range []string{`{"cycle_start_day":0}`, `{"cycle_start_day":29}`, `{}`, `{"theme":"ungu"}`} {
		if w := e.do("PUT", "/api/settings", b); w.Code != 400 {
			t.Errorf("settings %s = %d, mau 400", b, w.Code)
		}
	}
	if w := e.do("PUT", "/api/settings", `{"cycle_start_day":25}`); w.Code != 200 {
		t.Fatalf("simpan settings = %d", w.Code)
	}
	if w := e.do("GET", "/api/settings", ""); strings.TrimSpace(w.Body.String()) != `{"cycle_start_day":25,"theme":"system"}` {
		t.Errorf("baca settings = %s", w.Body)
	}
	if w := e.do("PUT", "/api/settings", `{"theme":"dark"}`); !strings.Contains(w.Body.String(), `"cycle_start_day":25,"theme":"dark"`) {
		t.Errorf("ubah tema harus menjaga cycle_start_day: %s", w.Body)
	}
	w := e.do("GET", "/api/summary?cycle=2025-03-10", "")
	if !strings.Contains(w.Body.String(), `"cycle_start":"2025-02-25"`) || !strings.Contains(w.Body.String(), `"cycle_end":"2025-03-24"`) {
		t.Errorf("summary cycle = %s", w.Body)
	}
	if w := e.do("GET", "/api/summary?cycle=besok", ""); w.Code != 400 {
		t.Errorf("cycle salah format = %d, mau 400", w.Code)
	}
	if w := e.do("GET", "/api/summary/daily?days=0", ""); w.Code != 400 {
		t.Errorf("days=0 = %d, mau 400", w.Code)
	}
	if w := e.do("GET", "/api/summary/daily", ""); w.Code != 200 || strings.Count(w.Body.String(), `"date"`) != 7 {
		t.Errorf("daily default = %d %s", w.Code, w.Body)
	}
}

func TestSecurityHeadersAndBodyLimit(t *testing.T) {
	e := newEnv(t)
	w := e.do("GET", "/health", "")
	for h, want := range map[string]string{"X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer"} {
		if got := w.Header().Get(h); got != want {
			t.Errorf("%s = %q", h, got)
		}
	}
	if w.Header().Get("Content-Security-Policy") == "" {
		t.Error("CSP tidak ada")
	}
	big := `{"username":"tester","password":"` + strings.Repeat("a", 100<<10) + `"}`
	if w := e.do("POST", "/api/login", big); w.Code != 400 {
		t.Errorf("body besar = %d, mau 400", w.Code)
	}
}

func TestLimiterWindowExpires(t *testing.T) {
	l := &limiter{m: map[string]attempt{"1.1.1.1": {n: maxFails, since: time.Now().Add(-window - time.Second)}}}
	if !l.allow("1.1.1.1") {
		t.Error("blokir harus lepas setelah jendela waktu berlalu")
	}
}
