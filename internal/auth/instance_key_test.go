package auth

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Akkadius/spire/internal/encryption"
	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/models"
	"github.com/Akkadius/spire/internal/spireconfig"
	"github.com/Akkadius/spire/internal/user"
	"github.com/labstack/echo/v4"
	gocache "github.com/patrickmn/go-cache"
)

func TestInstanceKeyAcrossRestarts(t *testing.T) {
	cfg := spireconfig.Config{EncryptionKey: strings.Repeat("ac", 32)}
	for _, override := range []string{"", "separate-test-signing-key"} {
		t.Setenv("JWT_SECRET_KEY", override)
		crypt := encryption.NewEncrypter(logger.NewAppLogger(), cfg)
		wantSigningKey := cfg.EncryptionKey
		if override != "" {
			wantSigningKey = override
		}
		if string(cfg.JWTSigningKey()) != wantSigningKey || os.Getenv("JWT_SECRET_KEY") != override {
			t.Fatal("unexpected signing key or process environment change")
		}
		ciphertext := crypt.Encrypt("test-password", crypt.GetEncryptionKey())
		token, err := NewController(nil, nil, cfg).createJwtToken("17")
		if err != nil {
			t.Fatal(err)
		}

		restarted := encryption.NewEncrypter(logger.NewAppLogger(), cfg)
		if restarted.Decrypt(ciphertext, restarted.GetEncryptionKey()) != "test-password" {
			t.Fatal("could not decrypt data after restart")
		}
		cache := gocache.New(time.Minute, 0)
		cache.SetDefault("user-17", models.User{ID: 17, Provider: user.LoginProviderLocal})
		m := user.NewContextMiddleware(nil, cache, cfg)
		e := echo.New()
		e.Use(m.HandleHeader(), m.HandleQuerystring())
		e.GET("/", func(c echo.Context) error {
			if u, ok := c.Get("user").(models.User); !ok || u.ID != 17 {
				t.Fatal("signed token did not restore the expected user")
			}
			return c.NoContent(http.StatusNoContent)
		})
		header := httptest.NewRequest(http.MethodGet, "/", nil)
		header.Header.Set("Authorization", "Bearer "+token)
		query := httptest.NewRequest(http.MethodGet, "/?jwt="+token, nil)
		for _, req := range []*http.Request{header, query} {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent {
				t.Fatalf("token verification returned HTTP %d", rec.Code)
			}
		}
	}
}
