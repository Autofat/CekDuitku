package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"cekduitku/internal/auth"
	"cekduitku/internal/expense"
)

const cookieName = "session"

type loginReq struct {
	Username string `json:"username" binding:"required,max=64"`
	Password string `json:"password" binding:"required,max=256"`
}

func (s *server) login(c *gin.Context) {
	ip := c.ClientIP()
	if !s.limiter.allow(ip) {
		fail(c, http.StatusTooManyRequests, "terlalu banyak percobaan, coba lagi nanti")
		return
	}
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "username dan password wajib diisi")
		return
	}
	ctx := c.Request.Context()
	uid, err := auth.CheckLogin(ctx, s.db, req.Username, req.Password)
	if errors.Is(err, auth.ErrInvalid) {
		s.limiter.fail(ip)
		time.Sleep(s.failDelay)
		fail(c, http.StatusUnauthorized, "username atau password salah")
		return
	}
	if err != nil {
		serverError(c, err)
		return
	}
	token, err := auth.NewSession(ctx, s.db, uid)
	if err != nil {
		serverError(c, err)
		return
	}
	s.limiter.reset(ip)
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(cookieName, token, int(auth.SessionTTL.Seconds()), "/", "", true, true)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *server) logout(c *gin.Context) {
	if token, err := c.Cookie(cookieName); err == nil {
		if err := auth.DeleteSession(c.Request.Context(), s.db, token); err != nil {
			serverError(c, err)
			return
		}
	}
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(cookieName, "", -1, "/", "", true, true)
	c.Status(http.StatusNoContent)
}

type expenseReq struct {
	AmountIDR  int64      `json:"amount_idr" binding:"required"`
	Direction  string     `json:"direction" binding:"required"`
	Category   string     `json:"category" binding:"required"`
	Merchant   string     `json:"merchant"`
	Note       string     `json:"note"`
	OccurredAt *time.Time `json:"occurred_at"`
}

// bindExpense membaca dan memvalidasi body. occurred_at kosong berarti sekarang jika defaultNow.
func bindExpense(c *gin.Context, defaultNow bool) (expense.Input, bool) {
	var req expenseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "data tidak lengkap atau formatnya salah")
		return expense.Input{}, false
	}
	at := time.Now()
	switch {
	case req.OccurredAt != nil:
		at = *req.OccurredAt
	case !defaultNow:
		fail(c, http.StatusBadRequest, "occurred_at wajib diisi")
		return expense.Input{}, false
	}
	in := expense.Input{
		AmountIDR:  req.AmountIDR,
		Direction:  req.Direction,
		Category:   req.Category,
		Merchant:   strings.TrimSpace(req.Merchant),
		Note:       strings.TrimSpace(req.Note),
		OccurredAt: at,
	}
	if err := in.Validate(time.Now()); err != nil {
		domainError(c, err)
		return in, false
	}
	return in, true
}

func domainError(c *gin.Context, err error) {
	var ve expense.ValidationError
	switch {
	case errors.As(err, &ve):
		fail(c, http.StatusBadRequest, string(ve))
	case errors.Is(err, expense.ErrNotFound):
		fail(c, http.StatusNotFound, "transaksi tidak ditemukan")
	case errors.Is(err, expense.ErrCategoryNotFound):
		fail(c, http.StatusNotFound, "kategori tidak ditemukan")
	default:
		serverError(c, err)
	}
}

func paramID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		fail(c, http.StatusNotFound, "transaksi tidak ditemukan")
		return 0, false
	}
	return id, true
}

func (s *server) createExpense(c *gin.Context) {
	in, ok := bindExpense(c, true)
	if !ok {
		return
	}
	e, err := expense.Create(c.Request.Context(), s.db, in)
	if err != nil {
		domainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, e)
}

func (s *server) getExpense(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	e, err := expense.Get(c.Request.Context(), s.db, id)
	if err != nil {
		domainError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

func (s *server) updateExpense(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	in, ok := bindExpense(c, false)
	if !ok {
		return
	}
	e, err := expense.Update(c.Request.Context(), s.db, id, in)
	if err != nil {
		domainError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

func (s *server) deleteExpense(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	if err := expense.Delete(c.Request.Context(), s.db, id); err != nil {
		domainError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// cycleRange menentukan siklus dari ?cycle=YYYY-MM-DD (tanggal mana pun di dalam siklus), default hari ini.
func (s *server) cycleRange(c *gin.Context) (start, end time.Time, ok bool) {
	day, err := expense.CycleStartDay(c.Request.Context(), s.db)
	if err != nil {
		serverError(c, err)
		return
	}
	t := time.Now()
	if v := c.Query("cycle"); v != "" {
		if t, err = time.ParseInLocation(expense.DateLayout, v, expense.WIB); err != nil {
			fail(c, http.StatusBadRequest, "cycle harus berformat YYYY-MM-DD")
			return
		}
	}
	start, end = expense.CycleOf(t, day)
	return start, end, true
}

func (s *server) listExpenses(c *gin.Context) {
	start, end, ok := s.cycleRange(c)
	if !ok {
		return
	}
	list, err := expense.List(c.Request.Context(), s.db, start, end, c.Query("category"))
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (s *server) summary(c *gin.Context) {
	start, end, ok := s.cycleRange(c)
	if !ok {
		return
	}
	sum, err := expense.SummaryFor(c.Request.Context(), s.db, start, end)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, sum)
}

func (s *server) summaryDaily(c *gin.Context) {
	days := 7
	if v := c.Query("days"); v != "" {
		var err error
		if days, err = strconv.Atoi(v); err != nil || days < 1 || days > 90 {
			fail(c, http.StatusBadRequest, "days harus antara 1 dan 90")
			return
		}
	}
	list, err := expense.Daily(c.Request.Context(), s.db, time.Now(), days)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (s *server) summaryWeekly(c *gin.Context) {
	start, end, ok := s.cycleRange(c)
	if !ok {
		return
	}
	list, err := expense.Weekly(c.Request.Context(), s.db, start, end)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (s *server) summaryMerchants(c *gin.Context) {
	start, end, ok := s.cycleRange(c)
	if !ok {
		return
	}
	list, err := expense.Merchants(c.Request.Context(), s.db, start, end)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (s *server) listCategories(c *gin.Context) {
	list, err := expense.Categories(c.Request.Context(), s.db)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

type categoryReq struct {
	Label     string `json:"label" binding:"required"`
	Direction string `json:"direction"` // hanya dipakai saat menambah
	Color     string `json:"color" binding:"required"`
	Emoji     string `json:"emoji"`
}

func (s *server) createCategory(c *gin.Context) {
	var req categoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "nama dan warna wajib diisi")
		return
	}
	cat, err := expense.CreateCategory(c.Request.Context(), s.db, req.Label, req.Direction, req.Color, req.Emoji)
	if err != nil {
		domainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, cat)
}

func (s *server) updateCategory(c *gin.Context) {
	var req categoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "nama dan warna wajib diisi")
		return
	}
	cat, err := expense.UpdateCategory(c.Request.Context(), s.db, c.Param("key"), req.Label, req.Color, req.Emoji)
	if err != nil {
		domainError(c, err)
		return
	}
	c.JSON(http.StatusOK, cat)
}

func (s *server) deleteCategory(c *gin.Context) {
	if err := expense.DeleteCategory(c.Request.Context(), s.db, c.Param("key")); err != nil {
		domainError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type settingsBody struct {
	CycleStartDay int    `json:"cycle_start_day"`
	Theme         string `json:"theme"`
}

func (s *server) currentSettings(c *gin.Context) {
	ctx := c.Request.Context()
	day, err := expense.CycleStartDay(ctx, s.db)
	if err != nil {
		serverError(c, err)
		return
	}
	theme, err := expense.Theme(ctx, s.db)
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, settingsBody{day, theme})
}

func (s *server) getSettings(c *gin.Context) { s.currentSettings(c) }

// putSettings mengubah hanya field yang dikirim.
func (s *server) putSettings(c *gin.Context) {
	var req struct {
		CycleStartDay *int    `json:"cycle_start_day"`
		Theme         *string `json:"theme"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || (req.CycleStartDay == nil && req.Theme == nil) {
		fail(c, http.StatusBadRequest, "kirim cycle_start_day atau theme")
		return
	}
	ctx := c.Request.Context()
	if req.CycleStartDay != nil {
		if err := expense.SetCycleStartDay(ctx, s.db, *req.CycleStartDay); err != nil {
			domainError(c, err)
			return
		}
	}
	if req.Theme != nil {
		if err := expense.SetTheme(ctx, s.db, *req.Theme); err != nil {
			domainError(c, err)
			return
		}
	}
	s.currentSettings(c)
}
