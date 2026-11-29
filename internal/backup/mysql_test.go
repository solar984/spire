//go:build !windows

package backup

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/spireconfig"
	"github.com/labstack/echo/v4"
)

func TestBackupResult(t *testing.T) {
	for _, tc := range []struct {
		name, script, wantError string
	}{
		{"sql", "echo sql > backups/game.sql", ""},
		{"compressed", "echo gz > backups/game.sql.tar.gz\necho 'Compressed dump created at [backups/game.sql.tar.gz]'", ""},
		{"exit error after writing", "echo sql > backups/game.sql\necho 'dump failed' >&2\nexit 7", "exit status 7"},
		{"signal", "kill -TERM $$", "signal:"},
		{"missing", "true", "checking backup file"},
		{"empty", "touch backups/game.sql", "nonempty regular"},
		{"directory", "mkdir backups/game.sql", "nonempty regular"},
		{"stale", "echo old > backups/game.sql\ntouch -t 200001010000 backups/game.sql", "predates"},
		{"no reported path", "true", "did not report"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: filepath.Join(dir, "eqemu_config.json")})
			for _, path := range []string{paths.GetBackupsDir(), paths.GetEQEmuServerBinPath()} {
				if err := os.Mkdir(path, 0755); err != nil {
					t.Fatal(err)
				}
			}
			script := "#!/bin/sh\npwd\n"
			if tc.name != "no reported path" {
				script += "echo 'Database dump created at [backups/game.sql]'\n"
			}
			if err := os.WriteFile(paths.GetWorldBinPath(), []byte(script+tc.script+"\n"), 0755); err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"dump_all_tables":true}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			if err := NewController(NewMysql(paths), paths).backupMysql(echo.New().NewContext(req, rec)); err != nil {
				t.Fatal(err)
			}
			var result MysqlBackupResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			cwd, _, _ := strings.Cut(result.StdOut, "\n")
			if cwd != dir || !strings.Contains(result.Command, "database:dump") {
				t.Fatalf("wrong working directory or command: %+v", result)
			}
			if tc.wantError != "" {
				if rec.Code != 500 || result.FilePath != "" || !strings.Contains(result.Error, tc.wantError) {
					t.Fatalf("HTTP %d: %+v", rec.Code, result)
				}
				return
			}
			want := filepath.Join(paths.GetBackupsDir(), "game.sql")
			if tc.name == "compressed" {
				want += ".tar.gz"
			}
			if rec.Code != 200 || result.FilePath != want || result.Error != "" {
				t.Fatalf("HTTP %d: %+v", rec.Code, result)
			}
		})
	}
}
