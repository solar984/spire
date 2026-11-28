package assets

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Akkadius/spire/internal/spireconfig"
	"github.com/labstack/echo/v4"
)

func TestServeLocalPreviewAssets(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	pack := t.TempDir()
	if err := os.Mkdir(filepath.Join(pack, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pack, "assets", "icon.txt"), []byte("local preview"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pack, "package.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	e := echo.New()
	e.Use(NewSpireAssets(spireconfig.Config{PreviewAssetsDir: pack}).ServeStatic())
	e.GET("/*", echo.NotFoundHandler)
	for _, tc := range []struct {
		url    string
		status int
	}{
		{"/eq-asset-preview-master/assets/icon.txt", http.StatusOK},
		{"/eq-asset-preview-master/package.json", http.StatusNotFound},
		{"/icon.txt", http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.url, nil))
		if rec.Code != tc.status || (rec.Code == http.StatusOK && rec.Body.String() != "local preview") {
			t.Errorf("%s: got %d %q", tc.url, rec.Code, rec.Body.String())
		}
	}
}
