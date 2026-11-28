package eqemuserverconfig

import (
	"encoding/json"
	"github.com/Akkadius/spire/internal/configfile"
	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Config is the struct type
type Config struct {
	logger           *logger.AppLogger
	pathmgmt         *pathmgmt.PathManagement
	mu               sync.Mutex
	cachedConfig     *EQEmuConfigJson
	cachedPath       string
	lastModifiedTime time.Time
}

// NewConfig creates a new Config struct
func NewConfig(logger *logger.AppLogger, pathmgmt *pathmgmt.PathManagement) *Config {
	return &Config{
		logger:   logger,
		pathmgmt: pathmgmt,
	}
}

// DatabaseConfig is the struct that represents the database configuration in eqemu_config.json
type DatabaseConfig struct {
	Db       string `json:"db,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     string `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type WebAdminLauncherConfig struct {
	// leaf nodes do not run any process but zones
	DistributedNodeType     string `json:"distributed_node_type,omitempty"`      // root or leaf
	DistributedMaxZoneCount int    `json:"distributed_max_zone_count,omitempty"` // max zone count for leaf nodes
}

type WebAdminConfig struct {
	Discord *struct {
		CrashLogWebhook string `json:"crash_log_webhook,omitempty"`
	} `json:"discord,omitempty"`
	Launcher *WebAdminLauncherConfig `json:"launcher,omitempty"`
}

// EQEmuConfigJson is the struct that represents the eqemu_config.json file
type EQEmuConfigJson struct {
	Server struct {
		Discord *struct {
			Channelid    string `json:"channelid"`
			Itemurl      string `json:"itemurl"`
			Refreshrate  string `json:"refreshrate"`
			Clientid     string `json:"clientid"`
			Clientsecret string `json:"clientsecret"`
			Serverid     string `json:"serverid"`
			Username     string `json:"username"`
		} `json:"discord,omitempty"`
		Zones struct {
			Defaultstatus string `json:"defaultstatus"`
			Ports         struct {
				Low  string `json:"low"`
				High string `json:"high"`
			} `json:"ports"`
		} `json:"zones,omitempty"`
		Qsdatabase *DatabaseConfig `json:"qsdatabase,omitempty"`
		// deprecated
		Chatserver *struct {
			Port string `json:"port"`
			Host string `json:"host"`
		} `json:"chatserver,omitempty"`
		// deprecated
		Mailserver *struct {
			Host string `json:"host"`
			Port string `json:"port"`
		} `json:"mailserver,omitempty"`
		// queryserver connection
		Queryserver *struct {
			Host string `json:"host"`
			Port string `json:"port"`
		} `json:"queryserver,omitempty"`
		// replaces chatserver and mailserver
		Ucs *struct {
			Host string `json:"host"`
			Port string `json:"port"`
		} `json:"ucs,omitempty"`
		World struct {
			AutoDatabaseUpdates *bool     `json:"auto_database_updates,omitempty"`
			Locked              worldLock `json:"locked,omitempty"`
			API                 struct {
				Enabled bool `json:"enabled"`
			} `json:"api,omitempty"`
			Address      string `json:"address,omitempty"`
			Localaddress string `json:"localaddress,omitempty"`
			Loginserver1 *struct {
				Port     string `json:"port"`
				Account  string `json:"account"`
				Password string `json:"password"`
				Host     string `json:"host"`
				Legacy   string `json:"legacy,omitempty"`
			} `json:"loginserver1,omitempty"`
			Loginserver2 *struct {
				Account  string `json:"account"`
				Password string `json:"password"`
				Legacy   string `json:"legacy,omitempty"`
				Host     string `json:"host"`
				Port     string `json:"port"`
			} `json:"loginserver2,omitempty"`
			Loginserver3 *struct {
				Account  string `json:"account"`
				Password string `json:"password"`
				Legacy   string `json:"legacy,omitempty"`
				Host     string `json:"host"`
				Port     string `json:"port"`
			} `json:"loginserver3,omitempty"`
			Loginserver4 *struct {
				Account  string `json:"account"`
				Password string `json:"password"`
				Legacy   string `json:"legacy,omitempty"`
				Host     string `json:"host"`
				Port     string `json:"port"`
			} `json:"loginserver4,omitempty"`
			Loginserver5 *struct {
				Account  string `json:"account"`
				Password string `json:"password"`
				Legacy   string `json:"legacy,omitempty"`
				Host     string `json:"host"`
				Port     string `json:"port"`
			} `json:"loginserver5,omitempty"`
			TCP struct {
				IP   string `json:"ip"`
				Port string `json:"port"`
			} `json:"tcp,omitempty"`
			Telnet struct {
				IP      string `json:"ip"`
				Port    string `json:"port"`
				Enabled string `json:"enabled"`
			} `json:"telnet,omitempty"`
			Key       string `json:"key"`
			Shortname string `json:"shortname"`
			Longname  string `json:"longname"`
		} `json:"world"`
		Database        *DatabaseConfig `json:"database"`
		ContentDatabase *DatabaseConfig `json:"content_database,omitempty"`
		Files           struct {
			Opcodes     string `json:"opcodes"`
			MailOpcodes string `json:"mail_opcodes"`
		} `json:"files"`
		Directories struct {
			Quests         string   `json:"quests,omitempty"`
			Plugins        string   `json:"plugins,omitempty"`
			Patches        string   `json:"patches,omitempty"`
			LuaModules     string   `json:"lua_modules,omitempty"`
			Maps           string   `json:"maps,omitempty"`
			SharedMemory   string   `json:"shared_memory,omitempty"`
			Logs           string   `json:"logs,omitempty"`
			Opcodes        string   `json:"opcodes,omitempty"`
			QuestPaths     []string `json:"quest_paths,omitempty"`
			PluginPaths    []string `json:"plugin_paths,omitempty"`
			LuaModulePaths []string `json:"lua_module_paths,omitempty"`
		} `json:"directories"`
	} `json:"server"`
	// Preserve the complete legacy section when the game configuration is displayed.
	WebAdmin       json.RawMessage `json:"web-admin,omitempty"`
	LegacyWebAdmin WebAdminConfig  `json:"-"`
	Spire          struct {
		HttpPort           int  `json:"http_port,omitempty"`
		DisableAutoUpdates bool `json:"disable_auto_updates,omitempty"` // disable auto updates
	} `json:"spire,omitempty"`
}

// Get reads the configured game file and caches the result for this reader.
func (e *Config) Get() (EQEmuConfigJson, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	path := e.pathmgmt.GetEQEmuServerConfigFilePath()
	stat, err := os.Stat(path)
	if err != nil {
		return EQEmuConfigJson{}, err
	}
	if e.cachedConfig != nil && e.cachedPath == path && stat.ModTime().Equal(e.lastModifiedTime) {
		return *e.cachedConfig, nil
	}
	e.logger.Debug().Any("path", path).Msg("Reading eqemu config file")
	body, err := os.ReadFile(path)
	if err != nil {
		return EQEmuConfigJson{}, err
	}
	var config EQEmuConfigJson
	if err := json.Unmarshal(body, &config); err != nil {
		return EQEmuConfigJson{}, err
	}
	if len(config.WebAdmin) != 0 {
		if err := json.Unmarshal(config.WebAdmin, &config.LegacyWebAdmin); err != nil {
			return EQEmuConfigJson{}, err
		}
	}
	e.cachedConfig = &config
	e.cachedPath = path
	e.lastModifiedTime = stat.ModTime()
	return config, nil
}

// Exists will return true if the eqemu_config.json file exists
func (e *Config) Exists() bool {
	info, err := os.Stat(e.pathmgmt.GetEQEmuServerConfigFilePath())
	return err == nil && info.Mode().IsRegular()
}

// Save will save the config to the eqemu_config.json file
func (e *Config) Save(c EQEmuConfigJson) error {
	file, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		return err
	}

	path := e.pathmgmt.GetEQEmuServerConfigFilePath()
	e.mu.Lock()
	defer e.mu.Unlock()
	// The legacy full editor also participates in the lock used by targeted edits.
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	} else if !os.IsNotExist(err) {
		return err
	}
	lock, err := configfile.LockDir(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer lock.Close()
	err = os.WriteFile(path, file, 0755)
	if err != nil {
		return err
	}

	e.cachedConfig = nil

	return nil
}
