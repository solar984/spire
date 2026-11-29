package spire

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

type InitCommand struct {
	command       *cobra.Command
	spireinit     *Init
	authEnabled   bool
	passwordStdin bool
	verifyAdmin   bool
}

func (c *InitCommand) Command() *cobra.Command {
	return c.command
}

// NewInitCommand creates a new spire:init command
func NewInitCommand(
	spireinit *Init,
) *InitCommand {
	i := &InitCommand{
		spireinit: spireinit,
		command: &cobra.Command{
			Use:     "spire:init username [password]",
			Short:   "Bootstraps Spire from the command-line without using the web interface",
			Example: "  spire spire:init --password-stdin admin < admin-password",
		},
	}

	i.command.Flags().BoolVarP(&i.authEnabled, "auth-enabled", "a", true, "Enable Spire authentication and authorization")
	i.command.Flags().BoolVar(&i.passwordStdin, "password-stdin", false, "Read one password line from a file or pipe on standard input")
	i.command.Flags().BoolVar(&i.verifyAdmin, "verify-admin", false, "Verify an existing local administrator login")
	i.command.MarkFlagsMutuallyExclusive("auth-enabled", "verify-admin")
	i.command.Args = func(cmd *cobra.Command, args []string) error {
		if i.passwordStdin {
			return cobra.ExactArgs(1)(cmd, args)
		}
		return cobra.ExactArgs(2)(cmd, args)
	}
	i.command.RunE = i.Handle

	return i
}

// Handle implementation of the Command interface
func (c *InitCommand) Handle(cmd *cobra.Command, args []string) error {
	var password string
	if c.passwordStdin {
		var err error
		password, err = readAdminPassword(cmd.InOrStdin())
		if err != nil {
			return err
		}
	} else {
		password = args[1]
	}
	if c.verifyAdmin {
		if err := c.spireinit.settings.LoadSettings(); err != nil {
			return fmt.Errorf("read Spire authentication settings: %w", err)
		}
		if !c.spireinit.IsAuthEnabled() {
			return errors.New("Spire user authentication is disabled or uninitialized")
		}
		valid, err, account := c.spireinit.spireuser.CheckUserLogin(args[0], password)
		if err != nil {
			return fmt.Errorf("verify local administrator: %w", err)
		}
		if !valid || !account.IsAdmin {
			return errors.New("password or administrator role does not match the local account")
		}
		return nil
	}

	// Convert bool to int
	var authEnabled int
	if c.authEnabled {
		authEnabled = 1
	}

	return c.spireinit.InitApp(
		&InitAppRequest{
			AuthEnabled: authEnabled,
			Username:    args[0],
			Password:    password,
		},
	)
}

func readAdminPassword(input io.Reader) (string, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return "", fmt.Errorf("read admin password from stdin: %w", err)
	}
	password := string(data)
	if line, ok := strings.CutSuffix(password, "\n"); ok {
		password = strings.TrimSuffix(line, "\r")
	}
	if password == "" || strings.ContainsAny(password, "\r\n\x00") {
		return "", errors.New("expected one nonempty password line on stdin")
	}
	return password, nil
}
