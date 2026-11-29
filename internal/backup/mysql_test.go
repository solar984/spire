//go:build !windows

package backup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/spireconfig"
)

func TestBackupRunsWorldInServerDirectory(t *testing.T) {
	dir := t.TempDir()
	paths := pathmgmt.NewPathManagement(spireconfig.Config{
		EQEmuConfigPath: filepath.Join(dir, "eqemu_config.json"),
	})
	if err := os.Mkdir(paths.GetEQEmuServerBinPath(), 0755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\npwd\necho 'Database dump created at [backups/game.sql]'\n"
	if err := os.WriteFile(paths.GetWorldBinPath(), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	result := NewMysql(paths).Backup(BackupRequest{DumpAllTables: true})
	cwd, _, _ := strings.Cut(result.StdOut, "\n")
	if cwd != dir {
		t.Fatalf("world working directory = %q, want %q", cwd, dir)
	}
}
