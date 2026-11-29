package pathmgmt

import (
	"path/filepath"
	"runtime"

	"github.com/Akkadius/spire/internal/spireconfig"
)

type PathManagement struct {
	eqemuConfigPath string
}

func NewPathManagement(config spireconfig.Config) *PathManagement {
	return &PathManagement{eqemuConfigPath: config.EQEmuConfigPath}
}

// SetServerPath lets the standalone EQEmu installer choose its target.
func (m *PathManagement) SetServerPath(serverPath string) {
	m.eqemuConfigPath = filepath.Join(serverPath, "eqemu_config.json")
}

func (m *PathManagement) GetEQEmuServerPath() string {
	return filepath.Dir(m.eqemuConfigPath)
}

func (m *PathManagement) GetEQEmuServerConfigFilePath() string {
	return m.eqemuConfigPath
}

const loginConfigFile = "login.json"

func (m *PathManagement) GetEqemuLoginServerConfigPath() string {
	return filepath.Join(m.GetEQEmuServerPath(), loginConfigFile)
}

const (
	binaryWorld       = "world"
	binaryZone        = "zone"
	binaryChatServer  = "ucs"
	binaryLoginserver = "loginserver"
	binaryQueryserver = "queryserv"
	binDir            = "bin"
	logsDir           = "logs"
	backupsDir        = "backups"
	questsDir         = "quests"
	mapsDir           = "maps"
)

// GetBinary returns the platform specific binary name
// Example linux = world, windows = world.exe
func GetBinary(s string) string {
	bin := s
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}

	return bin
}

func (m *PathManagement) GetEQEmuServerBinPath() string {
	return filepath.Join(m.GetEQEmuServerPath(), binDir)
}

func (m *PathManagement) GetLogsDirPath() string {
	return filepath.Join(m.GetEQEmuServerPath(), logsDir)
}

func (m *PathManagement) GetWorldBinPath() string {
	return filepath.Join(m.GetEQEmuServerBinPath(), GetBinary(binaryWorld))
}

func (m *PathManagement) GetZoneBinPath() string {
	return filepath.Join(m.GetEQEmuServerBinPath(), GetBinary(binaryZone))
}

func (m *PathManagement) GetUCSBinPath() string {
	return filepath.Join(m.GetEQEmuServerBinPath(), GetBinary(binaryChatServer))
}

func (m *PathManagement) GetLoginserverBinPath() string {
	return filepath.Join(m.GetEQEmuServerBinPath(), GetBinary(binaryLoginserver))
}

func (m *PathManagement) GetQSBinPath() string {
	return filepath.Join(m.GetEQEmuServerBinPath(), GetBinary(binaryQueryserver))
}

func (m *PathManagement) GetBackupsDir() string {
	return filepath.Join(m.GetEQEmuServerPath(), backupsDir)
}

func (m *PathManagement) GetQuestsDir() string {
	return filepath.Join(m.GetEQEmuServerPath(), questsDir)
}

func (m *PathManagement) GetMapsDir() string {
	return filepath.Join(m.GetEQEmuServerPath(), mapsDir)
}
