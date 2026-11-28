package spire

import (
	"fmt"
	"github.com/spf13/cobra"
)

type InitCommand struct {
	command   *cobra.Command
	spireinit *Init
}

func (c *InitCommand) Command() *cobra.Command {
	return c.command
}

// flagAuthEnabled is a flag that can be passed to the spire:init command
var flagAuthEnabled bool

// NewInitCommand creates a new spire:init command
func NewInitCommand(
	spireinit *Init,
) *InitCommand {
	i := &InitCommand{
		spireinit: spireinit,
		command: &cobra.Command{
			Use:   "spire:init [username] [password]",
			Short: "Bootstraps Spire from the command-line without using the web interface",
			Args:  cobra.MinimumNArgs(2),
		},
	}

	i.command.PersistentFlags().BoolVarP(&flagAuthEnabled, "auth-enabled", "a", true, "Whether or not Spire has authentication / authorization enabled")
	i.command.Run = i.Handle

	return i
}

// Handle implementation of the Command interface
func (c *InitCommand) Handle(_ *cobra.Command, args []string) {
	username := args[0]
	password := args[1]

	// Convert bool to int
	var authEnabled int
	if flagAuthEnabled {
		authEnabled = 1
	}

	err := c.spireinit.InitApp(
		&InitAppRequest{
			AuthEnabled: authEnabled,
			Username:    username,
			Password:    password,
		},
	)
	if err != nil {
		fmt.Println(err)
	}
}
