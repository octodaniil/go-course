package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type User struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Hash    string `json:"hash"`
	Salt    string `json:"salt"`
	Iter    int    `json:"iter"`
	Created int64  `json:"created"`
}

type session struct {
	UserID  string `json:"user"`
	Expires int64  `json:"expires"`
}

// Auth — аккаунты и сессии в JSON-файлах (рассчитано на небольшую группу людей).
type Auth struct {
	dir    string
	invite string // если задан — для регистрации нужен код приглашения

	mu       sync.Mutex
	users    map[string]*User   // id → user
	sessions map[string]session // sha256(token) → session

	failMu sync.Mutex
	fails  map[string]*failInfo
}

type failInfo struct {
	n     int
	until time.Time
}

const (
	cookieName = "gc_session"
	sessionTTL = 30 * 24 * time.Hour
	pbkdfIter  = 210_000
)

var reUserName = regexp.MustCompile(`^[\p{L}\p{N}_.-]{3,32}$`)

func NewAuth(dir, invite string) (*Auth, error) {
	a := &Auth{dir: dir, invite: invite, users: map[string]*User{}, sessions: map[string]session{}, fails: map[string]*failInfo{}}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	var users []*User
	if b, err := os.ReadFile(filepath.Join(dir, "users.json")); err == nil {
		if err := json.Unmarshal(b, &users); err != nil {
			return nil, err
		}
	}
	for _, u := range users {
		a.users[u.ID] = u
	}
	if b, err := os.ReadFile(filepath.Join(dir, "sessions.json")); err == nil {
		_ = json.Unmarshal(b, &a.sessions)
	}
	return a, nil
}

func (a *Auth) saveLocked() error {
	users := make([]*User, 0, len(a.users))
	for _, u := range a.users {
		users = append(users, u)
	}
	if err := writeJSONFile(filepath.Join(a.dir, "users.json"), users); err != nil {
		return err
	}
	t := now()
	for k, s := range a.sessions {
		if s.Expires < t {
			delete(a.sessions, k)
		}
	}
	return writeJSONFile(filepath.Join(a.dir, "sessions.json"), a.sessions)
}

func (a *Auth) Users() []User {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]User, 0, len(a.users))
	for _, u := range a.users {
		out = append(out, User{ID: u.ID, Name: u.Name, Created: u.Created})
	}
	return out
}

func (a *Auth) Register(name, password, invite string) (*User, error) {
	name = strings.TrimSpace(name)
	if !reUserName.MatchString(name) {
		return nil, errors.New("имя: 3–32 символа, буквы, цифры, _ . -")
	}
	if len([]rune(password)) < 8 {
		return nil, errors.New("пароль должен быть не короче 8 символов")
	}
	if a.invite != "" && subtle.ConstantTimeCompare([]byte(invite), []byte(a.invite)) != 1 {
		return nil, errors.New("неверный код приглашения")
	}
	salt := randomBytes(16)
	u := &User{
		ID: hex.EncodeToString(randomBytes(8)), Name: name, Iter: pbkdfIter, Created: now(),
		Salt: base64.StdEncoding.EncodeToString(salt),
		Hash: base64.StdEncoding.EncodeToString(pbkdf2SHA256([]byte(password), salt, pbkdfIter, 32)),
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, x := range a.users {
		if strings.EqualFold(x.Name, name) {
			return nil, errors.New("такое имя уже занято")
		}
	}
	a.users[u.ID] = u
	return u, a.saveLocked()
}

func (a *Auth) Login(name, password string) (*User, error) {
	a.mu.Lock()
	var u *User
	for _, x := range a.users {
		if strings.EqualFold(x.Name, strings.TrimSpace(name)) {
			u = x
		}
	}
	a.mu.Unlock()
	if u == nil {
		// Тратим столько же времени, чтобы не выдавать, существует ли пользователь.
		pbkdf2SHA256([]byte(password), []byte("dummy-salt-value"), pbkdfIter, 32)
		return nil, errors.New("неверное имя или пароль")
	}
	salt, _ := base64.StdEncoding.DecodeString(u.Salt)
	want, _ := base64.StdEncoding.DecodeString(u.Hash)
	if subtle.ConstantTimeCompare(pbkdf2SHA256([]byte(password), salt, u.Iter, len(want)), want) != 1 {
		return nil, errors.New("неверное имя или пароль")
	}
	return u, nil
}

func (a *Auth) NewSession(w http.ResponseWriter, r *http.Request, u *User) error {
	token := base64.RawURLEncoding.EncodeToString(randomBytes(32))
	a.mu.Lock()
	a.sessions[hashToken(token)] = session{UserID: u.ID, Expires: time.Now().Add(sessionTTL).Unix()}
	err := a.saveLocked()
	a.mu.Unlock()
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: isHTTPS(r), MaxAge: int(sessionTTL.Seconds()),
	})
	return nil
}

func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		a.mu.Lock()
		delete(a.sessions, hashToken(c.Value))
		_ = a.saveLocked()
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r)})
}

// UserFrom возвращает пользователя по cookie сессии.
func (a *Auth) UserFrom(r *http.Request) *User {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.sessions[hashToken(c.Value)]
	if !ok || s.Expires < now() {
		return nil
	}
	return a.users[s.UserID]
}

// Брутфорс-защита: после 10 неудачных попыток вход с IP блокируется на 5 минут.
func (a *Auth) blocked(ip string) bool {
	a.failMu.Lock()
	defer a.failMu.Unlock()
	f := a.fails[ip]
	return f != nil && time.Now().Before(f.until)
}

func (a *Auth) fail(ip string) {
	a.failMu.Lock()
	defer a.failMu.Unlock()
	f := a.fails[ip]
	if f == nil {
		f = &failInfo{}
		a.fails[ip] = f
	}
	f.n++
	if f.n >= 10 {
		f.n = 0
		f.until = time.Now().Add(5 * time.Minute)
	}
}

func (a *Auth) ok(ip string) {
	a.failMu.Lock()
	delete(a.fails, ip)
	a.failMu.Unlock()
}

func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			ip, _, _ := strings.Cut(xff, ",")
			return strings.TrimSpace(ip)
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

// pbkdf2SHA256 — PBKDF2 (RFC 8018) на HMAC-SHA256.
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hLen := prf.Size()
	blocks := (keyLen + hLen - 1) / hLen
	dk := make([]byte, 0, blocks*hLen)
	var idx [4]byte
	u := make([]byte, hLen)
	for block := 1; block <= blocks; block++ {
		prf.Reset()
		prf.Write(salt)
		binary.BigEndian.PutUint32(idx[:], uint32(block))
		prf.Write(idx[:])
		dk = prf.Sum(dk)
		t := dk[len(dk)-hLen:]
		copy(u, t)
		for n := 2; n <= iter; n++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for i := range u {
				t[i] ^= u[i]
			}
		}
	}
	return dk[:keyLen]
}

// ---------- пользователь в контексте запроса ----------

type ctxKey struct{}

func withUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

func userOf(r *http.Request) *User {
	u, _ := r.Context().Value(ctxKey{}).(*User)
	return u
}
