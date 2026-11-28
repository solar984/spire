// Package spireconfig reads the local settings shared by Spire web and its launcher.
package spireconfig

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	EQEmuConfigPath  string `json:"eqemu_config_path"`
	PreviewAssetsDir string `json:"preview_assets_dir"`
	EncryptionKey    string `json:"encryption_key"`
	LauncherStart    bool   `json:"launcher_start"`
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
	var cfg *Config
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
	dir := filepath.Dir(path)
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
