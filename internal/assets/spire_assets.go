package assets

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Akkadius/spire/internal/env"
	appmiddleware "github.com/Akkadius/spire/internal/http/middleware"
	"github.com/Akkadius/spire/internal/spireconfig"
	"github.com/labstack/echo/v4"
)

type SpireAssets struct {
	packDir string
}

func NewSpireAssets(config spireconfig.Config) *SpireAssets {
	return &SpireAssets{packDir: config.PreviewAssetsDir}
}

func (a SpireAssets) ServeStatic() echo.MiddlewareFunc {
	// The Vue dev server resolves these URLs under frontend/public.
	if env.IsAppEnvDev() {
		link := filepath.Join("frontend", "public", "eq-asset-preview-master")
		if info, err := os.Lstat(link); err == nil && info.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(link); err != nil {
				log.Fatal(err)
			}
		}
		if err := os.Symlink(a.packDir, link); err != nil {
			log.Fatal(err)
		}
	}

	const prefix = "/eq-asset-preview-master/assets"
	return appmiddleware.StaticAsset(appmiddleware.StaticConfig{
		Skipper: func(c echo.Context) bool {
			return !strings.HasPrefix(c.Request().URL.Path, prefix+"/")
		},
		Root:        "/",
		StripPrefix: filepath.FromSlash(prefix),
		Filesystem:  http.Dir(filepath.Join(a.packDir, "assets")),
	})
}
