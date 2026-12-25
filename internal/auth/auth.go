package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"

	"cekduitku/internal/store"
)

const SessionTTL = 30 * 24 * time.Hour

var ErrInvalid = errors.New("auth: tidak valid")

var b64 = base64.RawStdEncoding

// Hash membuat hash argon2id (parameter OWASP: 19 MiB, 2 iterasi, 1 thread; hemat untuk RAM server rumah).
func Hash(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
	return fmt.Sprintf("$argon2id$v=19$m=19456,t=2,p=1$%s$%s", b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

func Verify(password, encoded string) bool {
	p := strings.Split(encoded, "$")
	if len(p) != 6 || p[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var th uint8
	if _, err := fmt.Sscanf(p[3], "m=%d,t=%d,p=%d", &m, &t, &th); err != nil {
		return false
	}
	salt, err1 := b64.DecodeString(p[4])
	key, err2 := b64.DecodeString(p[5])
	if err1 != nil || err2 != nil || len(key) == 0 {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, t, m, th, uint32(len(key)))
	return subtle.ConstantTimeCompare(got, key) == 1
}

func CreateUser(ctx context.Context, db *sql.DB, username, password string) error {
	if username == "" || len(password) < 8 {
		return errors.New("username wajib diisi dan password minimal 8 karakter")
	}
	h, err := Hash(password)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO users (username, password_hash, created_at) VALUES (?, ?, ?)`,
		username, h, store.Format(time.Now()))
	if err != nil {
		return fmt.Errorf("simpan user: %w", err)
	}
	return nil
}

// dummyHash dipakai agar waktu respons sama baik username ada maupun tidak.
var dummyHash = sync.OnceValue(func() string {
	h, _ := Hash("dummy")
	return h
})

// CheckLogin mengembalikan id user, atau ErrInvalid jika username atau password salah.
func CheckLogin(ctx context.Context, db *sql.DB, username, password string) (int64, error) {
	var id int64
	var hash string
	err := db.QueryRowContext(ctx, `SELECT id, password_hash FROM users WHERE username = ?`, username).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		Verify(password, dummyHash())
		return 0, ErrInvalid
	}
	if err != nil {
		return 0, fmt.Errorf("cari user: %w", err)
	}
	if !Verify(password, hash) {
		return 0, ErrInvalid
	}
	return id, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// NewSession membuat token acak 32 byte. Hanya hash-nya yang disimpan.
func NewSession(ctx context.Context, db *sql.DB, userID int64) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now()
	// Sesi kedaluwarsa dibersihkan di sini; tidak perlu job terpisah.
	if _, err := db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, store.Format(now)); err != nil {
		return "", fmt.Errorf("bersihkan sesi: %w", err)
	}
	_, err := db.ExecContext(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		hashToken(token), userID, store.Format(now.Add(SessionTTL)))
	if err != nil {
		return "", fmt.Errorf("simpan sesi: %w", err)
	}
	return token, nil
}

// CheckSession mengembalikan nil jika token valid, ErrInvalid jika tidak ada atau kedaluwarsa.
func CheckSession(ctx context.Context, db *sql.DB, token string) error {
	var one int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM sessions WHERE token_hash = ? AND expires_at > ?`,
		hashToken(token), store.Format(time.Now())).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalid
	}
	if err != nil {
		return fmt.Errorf("cek sesi: %w", err)
	}
	return nil
}

func DeleteSession(ctx context.Context, db *sql.DB, token string) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hashToken(token)); err != nil {
		return fmt.Errorf("hapus sesi: %w", err)
	}
	return nil
}
