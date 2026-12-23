package e2auth

import (
	"time"
)

type ErrCode string

const (
	ErrCodeInvalidInput ErrCode = "invalid_input"
	//nolint:gosec // G101
	ErrCodeInvalidCredentials ErrCode = "invalid_credentials"
	ErrCodeInvalidPassword    ErrCode = "invalid_password"
	ErrCodeUserNotFound       ErrCode = "user_not_found"
	ErrCodeSessionFailed      ErrCode = "session_creation_failed"
	// ErrCodeCSRFTokenFailed     ErrCode = "csrf_token_failed"
	ErrCodeRateLimitExceeded   ErrCode = "rate_limit_exceeded"
	ErrCodeUserExists          ErrCode = "user_exists"
	ErrCodeInternalServerError ErrCode = "internal_server_error"
	ErrCodeUnauthorized        ErrCode = "unauthorized"
	ErrCodeInvalidCSRFToken    ErrCode = "invalid_csrf_token"
	ErrCodeInvalidToken        ErrCode = "invalid_token"
	ErrCodeForbidden           ErrCode = "forbidden"
	ErrCodeMFARequired         ErrCode = "mfa_required"
	ErrCodeAccountLocked       ErrCode = "account_locked"
)

type StatusCode string

const (
	StatusCodeError   StatusCode = "error"
	StatusCodeSuccess StatusCode = "success"
)

const (
	// issuerCSRF    = "csrf"
	issuerSession = "session"
	issuerRecover = "recover"

	// defaultSecretKey is the insecure built-in fallback; warn when it is used.
	defaultSecretKey = "secret key"
)

const (
	durationSession     = time.Hour * 24 * 30
	durationSessionLong = time.Hour * 24 * 365
	durationRecover     = time.Minute * 15
	durationEmailVerify = time.Minute * 15
	durationLock        = time.Minute * 15
	maxLoginFailures    = 5
	// durationCSRF        = time.Hour * 24
)

const (
	msgPasswordRule = "Password must be at least 8 characters with 1 uppercase, 1 lowercase, 1 digit, and 1 special character"
)

const (
	ctxKeyUserId    = "e2auth/user_id" // namespaced to avoid collisions with other packages
	ctxKeySessionId = "e2auth/session_id"
	ctxKeyCSRFToken = "e2auth/csrf_token"
	issuerUnlock    = "unlock"
	// csrfCookie/csrfFieldName implement the double-submit cookie CSRF pattern.
	csrfCookie    = "e2auth_csrf"
	csrfFieldName = "csrf_token"
	sessionCookie = "e2auth_session"
	langCookie    = "e2auth_lang"
)
