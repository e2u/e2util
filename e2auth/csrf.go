package e2auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// csrfToken returns the double-submit CSRF token for this request, creating
// and setting the cookie when the request does not carry one yet. The token
// is also stored in the gin context so page templates can render it.
func csrfToken(c *gin.Context) string {
	if tok, ok := c.Get(ctxKeyCSRFToken); ok {
		if s, _ := tok.(string); s != "" {
			return s
		}
	}
	tok, err := c.Cookie(csrfCookie)
	if err != nil || tok == "" {
		buf := make([]byte, 32)
		if _, rErr := rand.Read(buf); rErr != nil {
			if cfg != nil {
				cfg.logger.Errorf("csrf token generation failed: %v", rErr)
			}
			c.AbortWithStatusJSON(http.StatusInternalServerError, errResp(ErrCodeInternalServerError, rErr))
			return ""
		}
		tok = hex.EncodeToString(buf)
		secure := c.Request.TLS != nil
		c.SetCookie(csrfCookie, tok, int((24 * time.Hour).Seconds()), "/", "", secure, true)
	}
	c.Set(ctxKeyCSRFToken, tok)
	return tok
}

// csrfMiddleware enforces double-submit cookie CSRF protection on state-
// changing /auth requests. Two exemption classes are safe because browsers
// cannot forge them cross-site:
//   - requests carrying an Authorization header (bearer API clients);
//   - requests with a JSON content type (cross-site JSON requires a CORS
//     preflight, which this server does not answer with permissive headers).
//
// Everything else must present the token either as the "csrf_token" form
// field (server-rendered pages) or the X-CSRF-Token header (SPAs, which can
// fetch it from GET /auth/csrf).
func csrfMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			csrfToken(c)
			c.Next()
			return
		}
		if c.GetHeader("Authorization") != "" {
			c.Next()
			return
		}
		if strings.HasPrefix(c.ContentType(), "application/json") {
			c.Next()
			return
		}
		cookieTok, err := c.Cookie(csrfCookie)
		formTok := c.PostForm(csrfFieldName)
		if formTok == "" {
			formTok = c.GetHeader("X-CSRF-Token")
		}
		if err != nil || cookieTok == "" || formTok == "" ||
			subtle.ConstantTimeCompare([]byte(cookieTok), []byte(formTok)) != 1 {
			c.AbortWithStatusJSON(http.StatusForbidden, errResp(ErrCodeInvalidCSRFToken, "CSRF token missing or mismatched"))
			return
		}
		c.Next()
	}
}

// csrfEndpoint exposes the token to SPA clients that cannot read the
// HttpOnly cookie: GET /auth/csrf -> {"data": {"csrf_token": "..."}}.
func csrfEndpoint(c *gin.Context) {
	if c.Request.Method != http.MethodGet {
		c.AbortWithStatusJSON(http.StatusMethodNotAllowed, errResp(ErrCodeInvalidInput, "method not allowed"))
		return
	}
	tok := csrfToken(c)
	if tok == "" {
		return // csrfToken already aborted
	}
	c.JSON(http.StatusOK, successResp(gin.H{"csrf_token": tok}))
}
