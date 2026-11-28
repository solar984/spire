package boot

import (
	"github.com/Akkadius/spire/internal/console/cmd"
	"github.com/Akkadius/spire/internal/eqemuserver"
	"github.com/Akkadius/spire/internal/eqtraders"
	"github.com/Akkadius/spire/internal/generators"
	"github.com/Akkadius/spire/internal/model"
	"github.com/Akkadius/spire/internal/spire"
	"github.com/Akkadius/spire/internal/user"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
	"github.com/spf13/cobra"
)

// commandSet is a Wire provider set that returns a slice of commands
var commandSet = wire.NewSet(
	cmd.NewHelloWorldCommand,
	user.NewCreateCommand,
	model.NewGeneratorCommand,
	cmd.NewHttpServeCommand,
	cmd.NewRoutesListCommand,
	spire.NewMigrateCommand,
	generators.NewRaceModelMapsCommand,
	cmd.NewTestFilesystemCommand,
	spire.NewInitCommand,
	user.NewChangePasswordCommand,
	spire.NewCrashAnalyticsCommand,
	eqemuserver.NewLauncherCmd,
	eqemuserver.NewLauncherShimCmd,
	eqtraders.NewScrapeCommand,
	eqtraders.NewImportCommand,
	ProvideCommands,
)

// ProvideCommands is a Wire provider function that returns a slice of commands
func ProvideCommands(
	helloWorldCommand *cmd.HelloWorldCommand,
	userCreateCommand *user.CreateCommand,
	generateModelsCommand *model.GeneratorCommand,
	httpServeCommand *cmd.HttpServeCommand,
	routesListCommand *cmd.RoutesListCommand,
	spireMigrateCommand *spire.MigrateCommand,
	generateRaceModelMapsCommand *generators.RaceModelMapsCommand,
	testFilesystemCmd *cmd.TestFilesystemCommand,
	spireInstallCmd *spire.InitCommand,
	userChangePasswordCmd *user.ChangePasswordCommand,
	spireCrashAnalyticsCommand *spire.CrashAnalyticsFingerprintBackfillCommand,
	eqEmuServerLauncherCommand *eqemuserver.LauncherCmd,
	eqEmuServerLauncherShimCommand *eqemuserver.LauncherShimCmd,
	scrapeEqtradersCommand *eqtraders.ScrapeCommand,
	importEqtradersCommand *eqtraders.ImportCommand,
) []*cobra.Command {
	return []*cobra.Command{
		helloWorldCommand.Command(),
		userCreateCommand.Command(),
		generateModelsCommand.Command(),
		httpServeCommand.Command(),
		routesListCommand.Command(),
		spireMigrateCommand.Command(),
		generateRaceModelMapsCommand.Command(),
		testFilesystemCmd.Command(),
		spireInstallCmd.Command(),
		userChangePasswordCmd.Command(),
		spireCrashAnalyticsCommand.Command(),
		scrapeEqtradersCommand.Command(),
		importEqtradersCommand.Command(),
		eqEmuServerLauncherCommand.Command(),
		eqEmuServerLauncherShimCommand.Command(),
	}
}
