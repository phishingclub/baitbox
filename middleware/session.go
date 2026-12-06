package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/phishingclub/baitbox/crypto"
	"github.com/phishingclub/baitbox/database"
	"github.com/phishingclub/baitbox/service"
)

// SessionCookieName is the operator session cookie.
const SessionCookieName = "baitbox_session"

// contextOperatorKey is where the authenticated operator is stored on the Gin
// context.
const contextOperatorKey = "operator"

// contextAPIKeyKey is where the API key that authenticated the request is
// stored on the Gin context. It is absent for a session request.
const contextAPIKeyKey = "apiKey"

// apiKeyRoutes are the only routes an operator API key can reach, as method and
// route pattern. They cover packages, package previews, listing and creating
// namespaces, and tag colors. Everything that manages access is left out:
// operators, passwords, second factors, read tokens, API keys, the update and
// instance routes, and changing or removing a namespace. Deleting a version or
// a whole package is left out too: either frees a version number, and a key
// could then publish other content under it. A key can yank instead. A route
// not listed here refuses a key, so a new admin route is closed to keys until
// it is added.
var apiKeyRoutes = map[string]bool{
	"GET /api/v1/me":                                                 true,
	"GET /api/v1/admin/namespaces":                                   true,
	"POST /api/v1/admin/namespaces":                                  true,
	"GET /api/v1/admin/tags":                                         true,
	"POST /api/v1/admin/tags":                                        true,
	"GET /api/v1/admin/packages":                                     true,
	"POST /api/v1/admin/packages":                                    true,
	"GET /api/v1/admin/packages/:ns/:name":                           true,
	"GET /api/v1/admin/packages/:ns/:name/dependents":                true,
	"PATCH /api/v1/admin/packages/:ns/:name/meta":                    true,
	"GET /api/v1/admin/packages/:ns/:name/versions/:version/source":  true,
	"GET /api/v1/admin/packages/:ns/:name/versions/:version/archive": true,
	"POST /api/v1/admin/packages/:ns/:name/versions/:version/yank":   true,
	"GET /api/v1/admin/packages/:ns/:name/previews":                  true,
	"POST /api/v1/admin/packages/:ns/:name/previews":                 true,
	"PATCH /api/v1/admin/packages/:ns/:name/previews/order":          true,
	"GET /api/v1/admin/packages/:ns/:name/previews/:sha":             true,
	"DELETE /api/v1/admin/packages/:ns/:name/previews/:sha":          true,
}

// APIKeyRoutes returns the routes an API key can reach, as "METHOD pattern".
func APIKeyRoutes() []string {
	out := make([]string, 0, len(apiKeyRoutes))
	for r := range apiKeyRoutes {
		out = append(out, r)
	}
	return out
}

// Auth guards routes using the operator session cookie, and the admin JSON API
// also by an operator API key.
type Auth struct {
	sessions *service.SessionService
	// apiKeys verifies operator API keys. Nil means keys are not accepted.
	apiKeys *service.APIKeyService
	// audit records refused API key use.
	audit *service.AuditService
	// forcePasswordChange blocks an operator whose password was issued rather
	// than chosen from everything except the routes in passwordChangeAllowed.
	forcePasswordChange bool
}

// passwordChangeAllowed are the guarded routes an operator who must change the
// password can still reach: the session check and the change itself.
var passwordChangeAllowed = map[string]bool{
	"/api/v1/me":                    true,
	"/api/v1/admin/change-password": true,
}

// NewAuth constructs an Auth guard. With forcePasswordChange set, an operator
// flagged MustChangePassword is held to the change password routes.
func NewAuth(sessions *service.SessionService, forcePasswordChange bool) *Auth {
	return &Auth{sessions: sessions, forcePasswordChange: forcePasswordChange}
}

// AcceptAPIKeys makes RequireAPI accept operator API keys on apiKeyRoutes, and
// records refused key use with audit.
func (a *Auth) AcceptAPIKeys(apiKeys *service.APIKeyService, audit *service.AuditService) {
	a.apiKeys = apiKeys
	a.audit = audit
}

// keyLabel is the part of a presented key that is safe to log: the stored
// prefix length, which is not enough to use the key.
func keyLabel(key string) string {
	if len(key) > crypto.APIKeyPrefixLen {
		return key[:crypto.APIKeyPrefixLen]
	}
	return crypto.APIKeyMark
}

// viaAPIKey handles a request that presents an operator API key and reports
// whether it may go on. The key is the only credential looked at: a session
// cookie sent with it is ignored, so a request never acts with more than the
// key allows. A bad key gets 401 and a route closed to keys gets 403.
func (a *Auth) viaAPIKey(c *gin.Context, key string) bool {
	if a.apiKeys == nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return false
	}
	k, op, err := a.apiKeys.Authenticate(key)
	if err != nil {
		// an unknown, deleted or expired key. The prefix tells a deleted key that
		// is still being tried from a random guess.
		a.audit.Record("APIKey.Rejected", "", "", c.ClientIP(), false,
			map[string]any{"prefix": keyLabel(key), "route": c.Request.Method + " " + c.FullPath()})
		c.AbortWithStatus(http.StatusUnauthorized)
		return false
	}
	if !apiKeyRoutes[c.Request.Method+" "+c.FullPath()] {
		// a working key reaching for a route keys cannot use is a sign it is in
		// the wrong hands.
		a.audit.Record("APIKey.RouteRefused", op.ID, op.Username, c.ClientIP(), false,
			map[string]any{"apiKey": k.Name, "apiKeyId": k.ID, "route": c.Request.Method + " " + c.FullPath()})
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "an API key cannot do this; sign in to the admin UI instead", "apiKeyRefused": true,
		})
		return false
	}
	if a.blockedByPasswordChange(c, op) {
		return false
	}
	c.Set(contextOperatorKey, op)
	c.Set(contextAPIKeyKey, k)
	return true
}

// PasswordChangeRequired reports whether the operator must set a new password
// before using anything else.
func (a *Auth) PasswordChangeRequired(op *database.Operator) bool {
	return a.forcePasswordChange && op != nil && op.MustChangePassword
}

// blockedByPasswordChange aborts with 403 when the operator must change the
// password and the matched route is not one of the allowed ones. It matches on
// the route pattern, so path tricks cannot reach another handler.
func (a *Auth) blockedByPasswordChange(c *gin.Context, op *database.Operator) bool {
	if !a.PasswordChangeRequired(op) || passwordChangeAllowed[c.FullPath()] {
		return false
	}
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
		"error": "change your password to continue", "passwordChangeRequired": true,
	})
	return true
}

// operator validates the session cookie and returns the operator, or nil.
func (a *Auth) operator(c *gin.Context) *database.Operator {
	cookie, err := c.Cookie(SessionCookieName)
	if err != nil || cookie == "" {
		return nil
	}
	op, err := a.sessions.Validate(cookie, c.ClientIP())
	if err != nil {
		return nil
	}
	return op
}

// HasSession reports whether the request carries a valid operator session. It is
// used to gate assets like the favicon that would otherwise let an anonymous
// scanner fingerprint the admin interface.
func (a *Auth) HasSession(c *gin.Context) bool {
	return a.operator(c) != nil
}

// RequireHTML guards the operator routes outside the JSON API, redirecting to
// the login page when unauthenticated.
func (a *Auth) RequireHTML() gin.HandlerFunc {
	return func(c *gin.Context) {
		op := a.operator(c)
		if op == nil {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		if a.blockedByPasswordChange(c, op) {
			return
		}
		c.Set(contextOperatorKey, op)
		c.Next()
	}
}

// RequireAPI guards admin JSON endpoints, returning 401 when unauthenticated.
// A request with an operator API key in the Authorization header is checked as
// that key; every other request needs the session cookie.
func (a *Auth) RequireAPI() gin.HandlerFunc {
	return func(c *gin.Context) {
		if key := crypto.ParseBearer(c.GetHeader("Authorization")); crypto.IsAPIKey(key) {
			if a.viaAPIKey(c, key) {
				c.Next()
			}
			return
		}
		op := a.operator(c)
		if op == nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		if a.blockedByPasswordChange(c, op) {
			return
		}
		c.Set(contextOperatorKey, op)
		c.Next()
	}
}

// OperatorFromContext returns the operator set by a guard, or nil.
func OperatorFromContext(c *gin.Context) *database.Operator {
	if v, ok := c.Get(contextOperatorKey); ok {
		if op, ok := v.(*database.Operator); ok {
			return op
		}
	}
	return nil
}

// APIKeyFromContext returns the API key that authenticated the request, or nil
// when it came with a session.
func APIKeyFromContext(c *gin.Context) *database.APIKey {
	if v, ok := c.Get(contextAPIKeyKey); ok {
		if k, ok := v.(*database.APIKey); ok {
			return k
		}
	}
	return nil
}
