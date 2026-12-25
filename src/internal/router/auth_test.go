package router_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/config"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/router"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/testdb"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/teststorage"
)

const testSecret = "test-secret-that-is-long-enough-for-hs256"

const registerAna = `{"name":" Ana Pop ","email":"Ana@Example.com","password":"parola123"}`

type account struct {
	ID    uint64 `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type response struct {
	Data struct {
		account
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
		User      account   `json:"user"`
	} `json:"data"`
	Error struct {
		Code    string            `json:"code"`
		Details map[string]string `json:"details"`
	} `json:"error"`
	raw string
}

func newAPI(t *testing.T) (http.Handler, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := testdb.New(t)
	api, err := router.New(config.Config{JWTSecret: testSecret, JWTTTL: time.Hour, S3: teststorage.Config()}, db)
	if err != nil {
		t.Fatal(err)
	}
	return api, db
}

func send(t *testing.T, api http.Handler, method, path, body, token string, wantStatus int) string {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		t.Fatalf("%s %s: status %d, want %d; body: %s", method, path, rec.Code, wantStatus, rec.Body)
	}
	return rec.Body.String()
}

func call(t *testing.T, api http.Handler, method, path, body, token string, wantStatus int) response {
	t.Helper()
	res := response{raw: send(t, api, method, path, body, token, wantStatus)}
	if wantStatus == http.StatusNoContent {
		return res
	}
	if err := json.Unmarshal([]byte(res.raw), &res); err != nil {
		t.Fatalf("%s %s: %v; body: %s", method, path, err, res.raw)
	}
	return res
}

func TestRegister(t *testing.T) {
	api, db := newAPI(t)

	res := call(t, api, "POST", "/api/auth/register",
		`{"name":" Ana Pop ","email":"Ana@Example.com","password":"parola123","role":"admin"}`, "", 201)

	if u := res.Data.User; u.Name != "Ana Pop" || u.Email != "ana@example.com" || u.Role != "member" {
		t.Errorf("unexpected user: %+v", u)
	}
	if left := time.Until(res.Data.ExpiresAt); left < 55*time.Minute || left > time.Hour {
		t.Errorf("token expires in %s, want about 1h", left)
	}

	var stored models.User
	if err := db.First(&stored, res.Data.User.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored.PasswordHash, "$2") {
		t.Errorf("password is not stored as a bcrypt hash")
	}
	if strings.Contains(res.raw, stored.PasswordHash) || strings.Contains(res.raw, "password") {
		t.Errorf("response exposes the password: %s", res.raw)
	}

	me := call(t, api, "GET", "/api/auth/me", "", res.Data.Token, 200)
	if me.Data.ID != stored.ID || me.Data.Email != "ana@example.com" {
		t.Errorf("unexpected /me: %s", me.raw)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	api, _ := newAPI(t)
	call(t, api, "POST", "/api/auth/register", registerAna, "", 201)

	res := call(t, api, "POST", "/api/auth/register",
		`{"name":"Alta Ana","email":"ANA@example.com","password":"parola123"}`, "", 409)
	if res.Error.Code != "conflict" {
		t.Errorf("code = %q, want conflict", res.Error.Code)
	}
}

func TestRegisterSameEmailConcurrently(t *testing.T) {
	api, _ := newAPI(t)

	var wg sync.WaitGroup
	codes := make([]int, 5)
	for i := range codes {
		wg.Go(func() {
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, httptest.NewRequest("POST", "/api/auth/register", strings.NewReader(registerAna)))
			codes[i] = rec.Code
		})
	}
	wg.Wait()

	count := map[int]int{}
	for _, code := range codes {
		count[code]++
	}
	if count[201] != 1 || count[409] != 4 {
		t.Errorf("status codes = %v, want one 201 and four 409", codes)
	}
}

func TestRegisterValidation(t *testing.T) {
	api, _ := newAPI(t)

	tests := []struct {
		name, body, field string
	}{
		{"missing name", `{"email":"a@b.ro","password":"parola123"}`, "name"},
		{"blank name", `{"name":"   ","email":"a@b.ro","password":"parola123"}`, "name"},
		{"NUL in name", `{"name":"a\u0000b","email":"a@b.ro","password":"parola123"}`, "name"},
		{"name too long", `{"name":"` + strings.Repeat("a", 101) + `","email":"a@b.ro","password":"parola123"}`, "name"},
		{"bad email", `{"name":"Ana","email":"not-an-email","password":"parola123"}`, "email"},
		{"short password", `{"name":"Ana","email":"a@b.ro","password":"1234567"}`, "password"},
		{"password over 72 bytes", `{"name":"Ana","email":"a@b.ro","password":"` + strings.Repeat("ș", 37) + `"}`, "password"},
		{"wrong type", `{"name":5,"email":"a@b.ro","password":"parola123"}`, "name"},
		{"broken JSON", `{"name":`, ""},
		{"empty body", ``, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := call(t, api, "POST", "/api/auth/register", tt.body, "", 400)
			if res.Error.Code != "invalid_input" {
				t.Errorf("code = %q, want invalid_input", res.Error.Code)
			}
			if tt.field != "" && (len(res.Error.Details) != 1 || res.Error.Details[tt.field] == "") {
				t.Errorf("details = %v, want only %q", res.Error.Details, tt.field)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	api, _ := newAPI(t)
	call(t, api, "POST", "/api/auth/register", registerAna, "", 201)

	res := call(t, api, "POST", "/api/auth/login", `{"email":"ANA@example.com","password":"parola123"}`, "", 200)
	call(t, api, "GET", "/api/auth/me", "", res.Data.Token, 200)

	wrongPassword := call(t, api, "POST", "/api/auth/login", `{"email":"ana@example.com","password":"gresita123"}`, "", 401)
	unknownEmail := call(t, api, "POST", "/api/auth/login", `{"email":"nimeni@example.com","password":"parola123"}`, "", 401)
	if wrongPassword.raw != unknownEmail.raw {
		t.Errorf("responses reveal whether the email exists:\n%s\n%s", wrongPassword.raw, unknownEmail.raw)
	}
}

func TestLogoutRevokesAllTokensOfThatUser(t *testing.T) {
	api, _ := newAPI(t)
	const login = `{"email":"ana@example.com","password":"parola123"}`

	phone := call(t, api, "POST", "/api/auth/register", registerAna, "", 201).Data.Token
	laptop := call(t, api, "POST", "/api/auth/login", login, "", 200).Data.Token
	other := call(t, api, "POST", "/api/auth/register",
		`{"name":"Dan","email":"dan@example.com","password":"parola123"}`, "", 201).Data.Token

	call(t, api, "POST", "/api/auth/logout", "", "", 401)
	call(t, api, "GET", "/api/auth/me", "", phone, 200)

	call(t, api, "POST", "/api/auth/logout", "", phone, 204)

	call(t, api, "GET", "/api/auth/me", "", phone, 401)
	call(t, api, "GET", "/api/auth/me", "", laptop, 401)
	call(t, api, "POST", "/api/auth/logout", "", phone, 401)
	call(t, api, "GET", "/api/auth/me", "", other, 200)

	again := call(t, api, "POST", "/api/auth/login", login, "", 200).Data.Token
	call(t, api, "GET", "/api/auth/me", "", again, 200)
}

func TestMeRejectsInvalidTokens(t *testing.T) {
	api, db := newAPI(t)
	user := call(t, api, "POST", "/api/auth/register", registerAna, "", 201).Data

	subject := strconv.FormatUint(user.User.ID, 10)
	claims := func(expires time.Duration) jwt.MapClaims {
		return jwt.MapClaims{"sub": subject, "ver": 1, "exp": time.Now().Add(expires).Unix()}
	}
	with := func(key string, value any) jwt.MapClaims {
		c := claims(time.Hour)
		c[key] = value
		return c
	}
	sign := func(method jwt.SigningMethod, key any, c jwt.Claims) string {
		token, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	secret := []byte(testSecret)

	// The same helper with valid input is accepted, so the rejections below are for the stated reason.
	call(t, api, "GET", "/api/auth/me", "", sign(jwt.SigningMethodHS256, secret, claims(time.Hour)), 200)

	tests := map[string]string{
		"missing":           "",
		"garbage":           "abc",
		"wrong secret":      sign(jwt.SigningMethodHS256, []byte("another secret"), claims(time.Hour)),
		"expired":           sign(jwt.SigningMethodHS256, secret, claims(-time.Minute)),
		"no expiry":         sign(jwt.SigningMethodHS256, secret, jwt.MapClaims{"sub": subject, "ver": 1}),
		"unsigned":          sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, claims(time.Hour)),
		"other algorithm":   sign(jwt.SigningMethodHS512, secret, claims(time.Hour)),
		"subject not an id": sign(jwt.SigningMethodHS256, secret, with("sub", "x")),
		"other version":     sign(jwt.SigningMethodHS256, secret, with("ver", 2)),
		"no version":        sign(jwt.SigningMethodHS256, secret, jwt.MapClaims{"sub": subject, "exp": time.Now().Add(time.Hour).Unix()}),
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			res := call(t, api, "GET", "/api/auth/me", "", token, 401)
			if res.Error.Code != "unauthorized" {
				t.Errorf("code = %q, want unauthorized", res.Error.Code)
			}
		})
	}

	t.Run("deleted user", func(t *testing.T) {
		if err := db.Delete(&models.User{}, user.User.ID).Error; err != nil {
			t.Fatal(err)
		}
		call(t, api, "GET", "/api/auth/me", "", user.Token, 401)
	})
}
