package e2auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupCSRFRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	conn := setupTestDB(t)
	r := gin.New()
	RegisterRouters(r, conn.RW())
	return r
}

func csrfCookies(w *httptest.ResponseRecorder) []*http.Cookie {
	var out []*http.Cookie
	for _, ck := range w.Result().Cookies() {
		if ck.Name == csrfCookie {
			out = append(out, ck)
		}
	}
	return out
}

func TestCSRFRejectsFormWithoutToken(t *testing.T) {
	r := setupCSRFRouter(t)
	form := url.Values{"username": {"csrfuser"}, "password": {"Abcdef1!"}, "email": {"csrf@example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCSRFRejectsMismatchedToken(t *testing.T) {
	r := setupCSRFRouter(t)
	form := url.Values{"username": {"csrfuser"}, "password": {"Abcdef1!"}, "email": {"csrf@example.com"}, csrfFieldName: {"wrong-token"}}
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: csrfCookie, Value: "cookie-token"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on mismatched token, got %d", w.Code)
	}
}

func TestCSRFAcceptsMatchingToken(t *testing.T) {
	r := setupCSRFRouter(t)

	// GET the register page: the middleware must set the CSRF cookie and the
	// rendered form must carry the token as a hidden field.
	req := httptest.NewRequest(http.MethodGet, "/auth/register", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	cookies := csrfCookies(w)
	if len(cookies) == 0 {
		t.Fatal("csrf cookie not set on GET /auth/register")
	}
	if !strings.Contains(w.Body.String(), `name="csrf_token"`) || !strings.Contains(w.Body.String(), cookies[0].Value) {
		t.Fatalf("register page missing hidden csrf field: %s", w.Body.String())
	}

	form := url.Values{
		"username":    {"csrfuser"},
		"password":    {"Abcdef1!"},
		"email":       {"csrf@example.com"},
		csrfFieldName: {cookies[0].Value},
	}
	req = httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code == http.StatusForbidden {
		t.Fatalf("valid CSRF token rejected: %s", w.Body.String())
	}
	if w.Code != http.StatusOK && w.Code != http.StatusSeeOther {
		t.Fatalf("unexpected code %d: %s", w.Code, w.Body.String())
	}
}

func TestCSRFExemptsJSONRequests(t *testing.T) {
	r := setupCSRFRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/auth/login",
		strings.NewReader(`{"email":"nobody@example.com","password":"Abcdef1!"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code == http.StatusForbidden {
		t.Fatalf("JSON request blocked by CSRF middleware: %s", w.Body.String())
	}
}

func TestCSRFExemptsBearerRequests(t *testing.T) {
	r := setupCSRFRouter(t)
	form := url.Values{"username": {"csrfuser"}, "password": {"Abcdef1!"}, "email": {"csrf@example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer sometesttoken")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code == http.StatusForbidden {
		t.Fatalf("bearer request blocked by CSRF middleware: %s", w.Body.String())
	}
}

func TestCSRFCookieIssuedOnGET(t *testing.T) {
	r := setupCSRFRouter(t)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
	if len(csrfCookies(w)) == 0 {
		t.Fatal("csrf cookie not set")
	}
}

func TestCSRFCookieXorEndpoint(t *testing.T) {
	r := setupCSRFRouter(t)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/csrf", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /auth/csrf = %d: %s", w.Code, w.Body.String())
	}
	if len(csrfCookies(w)) == 0 {
		t.Fatal("/auth/csrf did not set cookie")
	}
	if !strings.Contains(w.Body.String(), `"csrf_token"`) {
		t.Fatalf("body missing token: %s", w.Body.String())
	}
}
