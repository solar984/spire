package boot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Akkadius/spire/internal/eqemuserverconfig"
	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/spireconfig"
)

func TestSpireRequiresItsOwnDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "eqemu_config.json")
	game := `{"server":{"database":{"db":"eqemu"},"content_database":{"db":"content"},"qsdatabase":{"db":"logs"}}}`
	if err := os.WriteFile(path, []byte(game), 0600); err != nil {
		t.Fatal(err)
	}
	instance := spireconfig.Config{EQEmuConfigPath: path}
	log := logger.NewAppLogger()
	server := eqemuserverconfig.NewConfig(log, pathmgmt.NewPathManagement(instance))
	t.Setenv("MYSQL_SPIRE_DATABASE", "legacy")
	for _, tc := range []struct{ name, want string }{
		{"", "database requires"}, {"EqEmU", "different name"},
		{"content", "different name"}, {"logs", "different name"},
		{"spire", "read Spire database password"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			instance.Database = spireconfig.DatabaseConfig{DB: tc.name, Host: "other-host", Port: 3306,
				Username: "spire", PasswordFile: filepath.Join(t.TempDir(), "missing")}
			_, err := provideAppDbConnections(server, instance, log)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q before dialing, got %v", tc.want, err)
			}
		})
	}
}
