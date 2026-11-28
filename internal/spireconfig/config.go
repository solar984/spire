// Package spireconfig reads the local settings shared by Spire web and its launcher.
package spireconfig

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type LauncherOptions struct {
	RunSharedMemory             bool     `json:"run_shared_memory"`
	RunLoginserver              bool     `json:"run_loginserver"`
	RunQueryServ                bool     `json:"run_queryserv"`
	RunUcs                      bool     `json:"run_ucs"`
	MinZoneProcesses            int      `json:"min_zone_processes"`
	StaticZones                 []string `json:"static_zones"`
	DeleteLogFilesOlderThanDays int      `json:"delete_log_files_older_than_days"`
}

type QuestOptions struct {
	HotReload bool `json:"hot_reload"`
}

func defaultLauncher() LauncherOptions {
	return LauncherOptions{
		RunSharedMemory:             true,
		RunLoginserver:              true,
		RunQueryServ:                true,
		RunUcs:                      true,
		MinZoneProcesses:            10,
		StaticZones:                 []string{},
		DeleteLogFilesOlderThanDays: 7,
	}
}

func (o LauncherOptions) validate() error {
	if o.MinZoneProcesses < 1 {
		return fmt.Errorf("min_zone_processes must be at least 1")
	}
	if o.DeleteLogFilesOlderThanDays != -1 && o.DeleteLogFilesOlderThanDays < 1 {
		return fmt.Errorf("delete_log_files_older_than_days must be positive or -1 to disable")
	}
	return nil
}

func zoneNames(names []string) []string {
	zones := []string{}
	seen := make(map[string]bool)
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name != "" && !seen[name] {
			zones = append(zones, name)
			seen[name] = true
		}
	}
	return zones
}

type DatabaseConfig struct {
	Host         string `json:"host"`
	Port         uint16 `json:"port"`
	DB           string `json:"db"`
	Username     string `json:"username"`
	PasswordFile string `json:"password_file"`
}

type Config struct {
	Database         DatabaseConfig  `json:"database"`
	Launcher         LauncherOptions `json:"launcher"`
	Quests           QuestOptions    `json:"quests"`
	EQEmuConfigPath  string          `json:"eqemu_config_path"`
	PreviewAssetsDir string          `json:"preview_assets_dir"`
	EncryptionKey    string          `json:"encryption_key"`
	LauncherStart    bool            `json:"launcher_start"`
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "spire", "spire_config.json"), nil
}

func Load() (Config, error) {
	path, err := configPath()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return decodeConfig(path, data)
}

func decodeConfig(path string, data []byte) (Config, error) {
	cfg := &Config{Launcher: defaultLauncher(), Quests: QuestOptions{HotReload: true}}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	if cfg == nil {
		return Config{}, fmt.Errorf("expected a JSON object in %s", path)
	}
	if cfg.EncryptionKey == "" {
		return Config{}, fmt.Errorf("missing encryption_key in %s; run scripts/init-spire-config.sh", path)
	}
	if _, err := hex.DecodeString(cfg.EncryptionKey); len(cfg.EncryptionKey) != 64 || err != nil {
		return Config{}, fmt.Errorf("encryption_key in %s must be 64 hexadecimal characters", path)
	}
	if err := cfg.Launcher.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	cfg.Launcher.StaticZones = zoneNames(cfg.Launcher.StaticZones)
	dir := filepath.Dir(path)
	if cfg.Database.PasswordFile != "" {
		cfg.Database.PasswordFile = resolve(dir, cfg.Database.PasswordFile, "")
	}
	cfg.EQEmuConfigPath = resolve(dir, cfg.EQEmuConfigPath, "../server/eqemu_config.json")
	cfg.PreviewAssetsDir = resolve(dir, cfg.PreviewAssetsDir, "preview-assets")
	return *cfg, nil
}

// JWTSigningKey preserves an explicit signing-key override for existing deployments.
func (c Config) JWTSigningKey() []byte {
	if key := os.Getenv("JWT_SECRET_KEY"); key != "" {
		return []byte(key)
	}
	return []byte(c.EncryptionKey)
}

func resolve(dir, path, fallback string) string {
	if path == "" {
		path = fallback
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}
