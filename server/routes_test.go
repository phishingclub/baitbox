package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/phishingclub/baitbox/config"
	"github.com/phishingclub/baitbox/database"
	"github.com/phishingclub/baitbox/middleware"
	"github.com/phishingclub/baitbox/repository"
	"github.com/phishingclub/baitbox/service"
	"gorm.io/gorm"
)

func newTestEngines(t *testing.T) *Engines {
	t.Helper()
	e, _ := newTestEnv(t, false)
	return e
}

// newTestEnv builds both engines over a fresh database, with registry.public
// set to true or false, and returns the database for seeding.
func newTestEnv(t *testing.T, public bool) (*Engines, *gorm.DB) {
	t.Helper()
	return newTestEnvWith(t, func(c *config.Config) { c.Registry.Public = public })
}

// newTestEnvWith is newTestEnv with the config changed by edit first.
func newTestEnvWith(t *testing.T, edit func(*config.Config)) (*Engines, *gorm.DB) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "baitbox.sqlite3")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Env:            "dev",
		Registry:       config.Registry{Address: ":8112", TLSHost: "registry.test"},
		Administration: config.Administration{Address: ":8114", TLSHost: "admin.test"},
		Blobs:          config.Blobs{Path: filepath.Join(dir, "blobs")},
		Database:       config.Database{Path: dbPath},
	}
	edit(cfg)
	e, err := New(cfg, filepath.Join(dir, "config.json"), db, "dev")
	if err != nil {
		t.Fatal(err)
	}
	return e, db
}

func hasRoute(e *gin.Engine, method, path string) bool {
	for _, r := range e.Routes() {
		if r.Method == method && r.Path == path {
			return true
		}
	}
	return false
}

// TestFilesRouteOnlyOnRegistry: package files are never served from the admin
// origin, and no admin route exists on the registry listener.
func TestFilesRouteOnlyOnRegistry(t *testing.T) {
	e := newTestEngines(t)
	files := "/api/v1/packages/:ns/:name/:version/files/*path"
	if !hasRoute(e.Public, "GET", files) {
		t.Fatal("registry listener lacks the files route")
	}
	if hasRoute(e.Admin, "GET", files) {
		t.Fatal("admin listener serves package files")
	}
	for _, r := range e.Public.Routes() {
		if r.Path == "/api/v1/login" || r.Path == "/api/v1/admin/stats" || r.Path == "/admin/export" {
			t.Fatalf("registry listener has admin route %s", r.Path)
		}
	}
}

// TestAdminRegistryReadsNeedSession: the admin listener serves the registry
// protocol only to a signed in operator; registry reads belong on the
// registry listener.
func TestAdminRegistryReadsNeedSession(t *testing.T) {
	e := newTestEngines(t)
	for _, p := range []string{
		"/api/v1/info", "/api/v1/index", "/api/v1/packages/ns/pkg", "/api/v1/packages/ns/pkg/1.0.0",
		"/api/v1/packages/ns/pkg/1.0.0/download", "/api/v1/previews/ns/pkg/abc",
	} {
		w := httptest.NewRecorder()
		e.Admin.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("anonymous admin %s: %d", p, w.Code)
		}
	}
}

// TestAdminNoTrailingSlashRedirect: an address outside the admin allowlist gets
// 403 for a trailing slash variant of an admin route, never a redirect that
// would show the route exists.
func TestAdminNoTrailingSlashRedirect(t *testing.T) {
	e, _ := newTestEnvWith(t, func(c *config.Config) {
		// httptest requests come from 192.0.2.1.
		c.IPSecurity.AdminAllowed = []string{"198.51.100.0/24"}
	})
	for _, p := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/me/"},
		{http.MethodGet, "/api/v1/index/"},
		{http.MethodGet, "/api/v1/admin/stats/"},
		{http.MethodGet, "/api/v1/admin/namespaces/"},
		{http.MethodPost, "/api/v1/login/"},
		{http.MethodGet, "/admin/export/"},
		{http.MethodGet, "/api/v1/me"},
		{http.MethodGet, "/namespaces/"},
	} {
		w := httptest.NewRecorder()
		e.Admin.ServeHTTP(w, httptest.NewRequest(p.method, p.path, nil))
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s %s from outside the allowlist: %d, want 403", p.method, p.path, w.Code)
		}
	}
}

// newAPIKey makes an operator and an API key for it, and returns the operator
// service, the operator id and the clear key.
func newAPIKey(t *testing.T, db *gorm.DB, username string, expires *time.Time) (*service.OperatorService, string, string) {
	t.Helper()
	ops := service.NewOperatorService(repository.NewOperatorRepository(db))
	op, err := ops.CreateOperator(username, "a long first passphrase 71")
	if err != nil {
		t.Fatal(err)
	}
	clear, _, err := service.NewAPIKeyService(repository.NewAPIKeyRepository(db)).Create("ci", expires, op.ID, op.AuthEpoch)
	if err != nil {
		t.Fatal(err)
	}
	return ops, op.ID, clear
}

// TestAPIKeyRoutesAreAdminPackageRoutes: every route open to an API key is a
// real admin route, and none of them manages access.
func TestAPIKeyRoutesAreAdminPackageRoutes(t *testing.T) {
	e := newTestEngines(t)
	for _, r := range middleware.APIKeyRoutes() {
		method, path, _ := strings.Cut(r, " ")
		if !hasRoute(e.Admin, method, path) {
			t.Errorf("api key route %q is not an admin route", r)
		}
		for _, closed := range []string{"operators", "tokens", "api-keys", "passkeys", "mfa", "stepup", "password",
			"update", "instance", "drafts", "/move", "namespaces/:id", "login", "/admin/export", "/admin/import"} {
			if strings.Contains(path, closed) {
				t.Errorf("api key route %q reaches %s", r, closed)
			}
		}
	}
}

// TestAPIKeyReach: a key acts as its operator on the package routes only, and
// stops working when it expires, when the operator sets a new password and when
// the operator is deleted.
func TestAPIKeyReach(t *testing.T) {
	e, db := newTestEnv(t, false)
	ops, opID, key := newAPIKey(t, db, "pusher", nil)

	for _, p := range []string{"/api/v1/admin/packages", "/api/v1/admin/namespaces", "/api/v1/admin/tags", "/api/v1/me"} {
		if w := hit(e.Admin, http.MethodGet, p, key); w.Code != http.StatusOK {
			t.Fatalf("key GET %s: %d %s", p, w.Code, w.Body.String())
		}
	}
	closed := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/admin/tokens"},
		{http.MethodPost, "/api/v1/admin/tokens"},
		{http.MethodGet, "/api/v1/admin/operators"},
		{http.MethodPost, "/api/v1/admin/operators"},
		{http.MethodGet, "/api/v1/admin/api-keys"},
		{http.MethodPost, "/api/v1/admin/api-keys"},
		{http.MethodDelete, "/api/v1/admin/api-keys/x"},
		{http.MethodPost, "/api/v1/admin/change-password"},
		{http.MethodPost, "/api/v1/admin/stepup"},
		{http.MethodDelete, "/api/v1/admin/namespaces/x"},
		{http.MethodPatch, "/api/v1/admin/namespaces/x"},
		{http.MethodPost, "/api/v1/admin/update/run"},
		{http.MethodPost, "/api/v1/admin/instance/disable-admin"},
		{http.MethodGet, "/api/v1/admin/stats"},
		{http.MethodDelete, "/api/v1/admin/packages/a/b/versions/1.0.0"},
		{http.MethodGet, "/api/v1/index"},
	}
	for _, c := range closed {
		if w := hit(e.Admin, c.method, c.path, key); w.Code != http.StatusForbidden {
			t.Fatalf("key %s %s: %d, want 403", c.method, c.path, w.Code)
		}
	}
	// every admin route outside the key list refuses a working key: 403 from the
	// JSON API, and never a 2xx from the routes that take a session only.
	open := map[string]bool{}
	for _, r := range middleware.APIKeyRoutes() {
		open[r] = true
	}
	for _, r := range e.Admin.Routes() {
		if open[r.Method+" "+r.Path] || !strings.HasPrefix(r.Path, "/api/v1/") {
			continue
		}
		path := strings.NewReplacer(":", "", "*", "").Replace(r.Path)
		w := hit(e.Admin, r.Method, path, key)
		if strings.HasPrefix(r.Path, "/api/v1/admin/") || r.Path == "/api/v1/me" {
			if w.Code != http.StatusForbidden {
				t.Errorf("key %s %s: %d, want 403", r.Method, r.Path, w.Code)
			}
		} else if w.Code >= 200 && w.Code < 300 && r.Path != "/api/v1/login" && r.Path != "/api/v1/logout" {
			t.Logf("open route reached with a key: %s %s %d", r.Method, r.Path, w.Code)
		}
	}
	// a namespace made with a key is private whatever the request asks for.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/namespaces",
		strings.NewReader(`{"name":"viakey","visibility":"public"}`))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.Admin.ServeHTTP(w, req)
	if w.Code != http.StatusOK && w.Code != http.StatusCreated {
		t.Fatalf("key creates a namespace: %d %s", w.Code, w.Body.String())
	}
	var made database.Namespace
	if err := db.Where("name = ?", "viakey").First(&made).Error; err != nil {
		t.Fatal(err)
	}
	if made.Visibility != database.VisibilityPrivate {
		t.Fatalf("namespace made with a key is %q, want private", made.Visibility)
	}
	// the routes outside the JSON API take a session only.
	if w := hit(e.Admin, http.MethodGet, "/admin/export", key); w.Code != http.StatusSeeOther {
		t.Fatalf("key GET /admin/export: %d, want a redirect to login", w.Code)
	}
	// the registry listener does not take an operator key.
	if w := hit(e.Public, http.MethodGet, "/api/v1/index", key); w.Code != http.StatusUnauthorized {
		t.Fatalf("key on the registry listener: %d", w.Code)
	}
	if w := hit(e.Admin, http.MethodGet, "/api/v1/admin/packages", key+"x"); w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong key: %d", w.Code)
	}

	past := time.Now().Add(-time.Minute)
	_, _, old := newAPIKey(t, db, "expired", &past)
	if w := hit(e.Admin, http.MethodGet, "/api/v1/admin/packages", old); w.Code != http.StatusUnauthorized {
		t.Fatalf("expired key: %d", w.Code)
	}

	if _, err := ops.ChangePassword(opID, "a long first passphrase 71", "another long passphrase 82", ""); err != nil {
		t.Fatal(err)
	}
	if w := hit(e.Admin, http.MethodGet, "/api/v1/admin/packages", key); w.Code != http.StatusUnauthorized {
		t.Fatalf("key after a password change: %d", w.Code)
	}

	// a create that was authenticated before a credential change writes no key
	// after it.
	keys := service.NewAPIKeyService(repository.NewAPIKeyRepository(db))
	var before database.Operator
	if err := db.First(&before, "id = ?", opID).Error; err != nil {
		t.Fatal(err)
	}
	if _, _, err := keys.Create("late", nil, opID, before.AuthEpoch-1); !errors.Is(err, service.ErrAPIKeyStale) {
		t.Fatalf("create with an old auth epoch: %v, want ErrAPIKeyStale", err)
	}
	// resetting the second factors removes keys too.
	fresh, _, err := keys.Create("fresh", nil, opID, before.AuthEpoch)
	if err != nil {
		t.Fatal(err)
	}
	if w := hit(e.Admin, http.MethodGet, "/api/v1/admin/packages", fresh); w.Code != http.StatusOK {
		t.Fatalf("fresh key: %d", w.Code)
	}
	if _, _, err := ops.ResetSecondFactors("pusher"); err != nil {
		t.Fatal(err)
	}
	if w := hit(e.Admin, http.MethodGet, "/api/v1/admin/packages", fresh); w.Code != http.StatusUnauthorized {
		t.Fatalf("key after a second factor reset: %d", w.Code)
	}

	_, goneID, gone := newAPIKey(t, db, "leaver", nil)
	if err := ops.DeleteOperator(goneID); err != nil {
		t.Fatal(err)
	}
	if w := hit(e.Admin, http.MethodGet, "/api/v1/admin/packages", gone); w.Code != http.StatusUnauthorized {
		t.Fatalf("key of a deleted operator: %d", w.Code)
	}
}
