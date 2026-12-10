package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// findUnknownCommand detects the unknown-command case that cobra's
// TraverseChildren routing swallows (issue #1043). It resolves args exactly as
// cobra will — on a throwaway command tree, restoring the package-level `global`
// afterwards so the real command's flag state is left untouched — and returns an
// error when resolution lands on a command that only groups subcommands (is not
// runnable) while an unconsumed non-flag token remains. It returns nil,
// deferring to cobra/ExecuteC, when args reach a runnable command, when nothing
// non-flag is left over (e.g. `kosli list` printing its own group help), or when
// Traverse itself errors (an unknown flag, --help, etc. — those paths are
// already handled downstream).
func findUnknownCommand(args []string) error {
	// newRootCmd reassigns the package-level `global` and binds the *real*
	// command's persistent-flag pointers to it. Building a probe here would
	// orphan those bindings (cobra would parse the user's flags into the old
	// struct while every RunE/initialize reads the new one), so save and restore
	// `global` around the probe.
	saved := global
	defer func() { global = saved }()

	probe, err := newRootCmd(io.Discard, io.Discard, args)
	if err != nil {
		return nil
	}
	// Resolve against the same normalization innerMain applies before executing,
	// so a space-form bool flag (e.g. `kosli list --debug false`) is not
	// mistaken for a leftover positional and reported as an unknown command.
	c, leftover, err := probe.Traverse(normalizeBoolFlagArgs(probe, args))
	if err != nil || c.Runnable() {
		return nil
	}
	token := firstNonFlag(leftover)
	if token == "" || namesSubcommand(c, token) {
		return nil
	}
	return fmt.Errorf("unknown command: %s\navailable subcommands are: %s", token, availableSubcommands(c))
}

func firstNonFlag(args []string) string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}
	return ""
}

// If the leftover token names a real subcommand, traversal stopped for some
// other reason (e.g. an unparseable flag ahead of it), not because the
// command is unknown. Defer to cobra/ExecuteC so the existing flag
// diagnostics still fire.
func namesSubcommand(cmd *cobra.Command, token string) bool {
	for _, subcommand := range cmd.Commands() {
		if subcommand.Name() == token || slices.Contains(subcommand.Aliases, token) {
			return true
		}
	}
	return false
}

func availableSubcommands(cmd *cobra.Command) string {
	names := []string{}
	for _, subcommand := range cmd.Commands() {
		if !subcommand.Hidden {
			names = append(names, strings.Split(subcommand.Use, " ")[0])
		}
	}
	return strings.Join(names, " | ")
}

func reportSubcommandFlagError(cmd *cobra.Command, args []string) (bool, error) {
	group, leftover, err := cmd.Traverse(args)
	if err != nil {
		return true, err
	}
	if !group.HasSubCommands() {
		return false, nil
	}
	message := "missing subcommand"
	if !strings.HasPrefix(leftover[0], "-") {
		message = fmt.Sprintf("unknown command: %s", leftover[0])
	}
	logger.Error("%s\navailable subcommands are: %s", message, availableSubcommands(group))
	// logger.Error terminates the process (os.Exit). Mark the error as handled
	// so this branch cannot also print the generic enriched error if that changes.
	return true, nil
}
