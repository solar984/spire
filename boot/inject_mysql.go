package boot

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Akkadius/spire/internal/database"
	"github.com/Akkadius/spire/internal/env"
	"github.com/Akkadius/spire/internal/eqemuserverconfig"
	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/spireconfig"
	driver "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

var databaseSet = wire.NewSet(provideAppDbConnections, provideEQEmuLocalDatabase)

// Legacy commands that take a single *gorm.DB operate on the emulator.
func provideEQEmuLocalDatabase(connections *database.Connections) *gorm.DB {
	return connections.EqemuDb()
}

func provideAppDbConnections(server *eqemuserverconfig.Config, instance spireconfig.Config, log *logger.AppLogger) (*database.Connections, error) {
	cfg, err := server.Get()
	if err != nil {
		return nil, fmt.Errorf("read game database configuration: %w", err)
	}
	game := cfg.Server.Database
	if game == nil || game.Db == "" {
		game = &eqemuserverconfig.DatabaseConfig{
			Host:     os.Getenv("MYSQL_EQEMU_HOST"),
			Port:     strconv.Itoa(env.GetInt("MYSQL_EQEMU_PORT", "3306")),
			Db:       os.Getenv("MYSQL_EQEMU_DATABASE"),
			Username: os.Getenv("MYSQL_EQEMU_USERNAME"),
			Password: os.Getenv("MYSQL_EQEMU_PASSWORD"),
		}
	}

	admin := instance.Database
	if admin.Host == "" || admin.DB == "" || admin.Username == "" || admin.Port == 0 || admin.PasswordFile == "" {
		return nil, fmt.Errorf("spire_config.json database requires host, port, db, username and password_file")
	}
	// Require distinct schema names even when two hostnames refer to the same MariaDB.
	for _, gameDB := range []*eqemuserverconfig.DatabaseConfig{game, cfg.Server.ContentDatabase, cfg.Server.Qsdatabase} {
		if gameDB != nil && strings.EqualFold(admin.DB, gameDB.Db) {
			return nil, fmt.Errorf("Spire database %q must have a different name from the game databases", admin.DB)
		}
	}
	secret, err := os.ReadFile(admin.PasswordFile)
	if err != nil {
		return nil, fmt.Errorf("read Spire database password: %w", err)
	}
	password := strings.TrimSuffix(strings.TrimSuffix(string(secret), "\n"), "\r")
	if password == "" || strings.ContainsAny(password, "\r\n") {
		return nil, fmt.Errorf("Spire database password_file must contain one nonempty line")
	}

	gameDB, err := openMySQL(game.Host, game.Port, game.Db, game.Username, game.Password)
	if err != nil {
		return nil, fmt.Errorf("open game database: %w", err)
	}
	spireDB, err := openMySQL(admin.Host, strconv.Itoa(int(admin.Port)), admin.DB, admin.Username, password)
	if err != nil {
		pool, _ := gameDB.DB()
		pool.Close()
		return nil, fmt.Errorf("open Spire database: %w", err)
	}
	return database.NewConnections(spireDB, gameDB, log), nil
}

func openMySQL(host, port, schema, username, password string) (*gorm.DB, error) {
	n, err := strconv.ParseUint(port, 10, 16)
	if host == "" || schema == "" || username == "" || err != nil || n == 0 {
		return nil, fmt.Errorf("expected host, database, username and a valid TCP port")
	}
	dsn := driver.NewConfig()
	dsn.User, dsn.Passwd, dsn.DBName = username, password, schema
	dsn.Net, dsn.Addr = "tcp", net.JoinHostPort(host, port)
	dsn.ParseTime, dsn.Loc = true, time.Local
	dsn.Params = map[string]string{"charset": "utf8mb4"}
	// This vendored driver puts the schema in the DSN verbatim. Verify that the
	// name checked above is the database the driver will actually select.
	encoded := dsn.FormatDSN()
	parsed, err := driver.ParseDSN(encoded)
	if err != nil || parsed.DBName != schema {
		return nil, fmt.Errorf("invalid database connection settings")
	}
	logMode := gormLogger.Silent
	if env.GetBool("MYSQL_QUERY_LOGGING", "false") {
		logMode = gormLogger.Info
	}
	db, err := gorm.Open(mysql.New(mysql.Config{DSN: encoded, DisableWithReturning: true}), &gorm.Config{
		SkipDefaultTransaction:                   true,
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   gormLogger.Default.LogMode(logMode),
	})
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetConnMaxLifetime(3 * time.Minute)
	if n := env.GetInt("MYSQL_MAX_IDLE_CONNECTIONS", "10"); n > 0 {
		pool.SetMaxIdleConns(n)
	}
	if n := env.GetInt("MYSQL_MAX_OPEN_CONNECTIONS", "150"); n > 0 {
		pool.SetMaxOpenConns(n)
	}
	return db, nil
}
