package backup

import (
	"errors"
	"fmt"
	"github.com/Akkadius/spire/internal/filepathcheck"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Mysql struct {
	pathmanager *pathmgmt.PathManagement
}

func NewMysql(pathmanager *pathmgmt.PathManagement) *Mysql {
	return &Mysql{pathmanager: pathmanager}
}

type BackupRequest struct {
	DumpAllTables   bool `json:"dump_all_tables"`
	ContentTables   bool `json:"content_tables"`
	PlayerTables    bool `json:"player_tables"`
	BotTables       bool `json:"bot_tables"`
	StateTables     bool `json:"state_tables"`
	SystemTables    bool `json:"system_tables"`
	QueryServTables bool `json:"query_serv_tables"`
	LoginTables     bool `json:"login_tables"`
	Compress        bool `json:"compress"`
}

type MysqlBackupResponse struct {
	Command  string `json:"command"`
	StdOut   string `json:"stdout"`
	FilePath string `json:"file_path"`
	Error    string `json:"error,omitempty"`
}

func (m *Mysql) Backup(r BackupRequest) (MysqlBackupResponse, error) {
	var args = []string{"database:dump"}

	args = append(args, "--table-lock=false")

	if r.DumpAllTables {
		args = append(args, "--all")
	} else {
		if r.ContentTables {
			args = append(args, "--content-tables")
		}
		if r.PlayerTables {
			args = append(args, "--player-tables")
		}
		if r.LoginTables {
			args = append(args, "--login-tables")
		}
		if r.SystemTables {
			args = append(args, "--system-tables")
		}
		if r.StateTables {
			args = append(args, "--state-tables")
		}
		if r.BotTables {
			args = append(args, "--bot-tables")
		}
	}

	if r.Compress {
		args = append(args, "--compress")
	}

	runPath := m.pathmanager.GetWorldBinPath()
	serverDir := m.pathmanager.GetEQEmuServerPath()
	cmd := exec.Command(runPath, args...)
	cmd.Dir = serverDir
	result := MysqlBackupResponse{Command: cmd.String()}
	if err := filepathcheck.ValidateSafePath(serverDir, runPath); err != nil {
		return result, err
	}

	started := time.Now()
	output, err := cmd.CombinedOutput()
	result.StdOut = StripAnsi(string(output))
	if err != nil {
		return result, fmt.Errorf("world database:dump failed: %w", err)
	}

	// With compression world reports the SQL file first, then the final archive.
	var path string
	for _, line := range strings.Split(result.StdOut, "\n") {
		if _, tail, ok := strings.Cut(line, "dump created at ["); ok {
			path, _, _ = strings.Cut(tail, "]")
		}
	}
	if path == "" {
		return result, errors.New("world did not report a backup file")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(serverDir, path)
	}
	if filepath.Dir(path) != m.pathmanager.GetBackupsDir() {
		return result, errors.New("world reported a file outside the backups directory")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return result, fmt.Errorf("checking backup file: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return result, errors.New("world did not produce a nonempty regular backup file")
	}
	// Titanium reuses filenames throughout the day. Allow for filesystem time resolution.
	if info.ModTime().Before(started.Truncate(time.Second)) {
		return result, errors.New("the reported backup file predates this run")
	}
	result.FilePath = path
	return result, nil
}
