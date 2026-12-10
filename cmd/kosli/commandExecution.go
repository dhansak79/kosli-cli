package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/kosli-dev/cli/internal/version"
	"github.com/spf13/cobra"
)

// innerMain runs cmd against args (args[0] being the program name) and turns
// the outcome into the process-level error, printing the update notice on the
// --version path and reporting errors in the friendliest available form.
func innerMain(cmd *cobra.Command, args []string) error {
	if err := prepareCommandArgs(cmd, args); err != nil {
		return err
	}
	executedCmd, err := cmd.ExecuteC()
	if err != nil {
		return commandExecutionError(cmd, executedCmd, args, err)
	}
	printVersionUpdateNotice(cmd.Root())
	return nil
}

func prepareCommandArgs(cmd *cobra.Command, args []string) error {
	if len(args) <= 1 {
		return nil
	}
	normalized := normalizeBoolFlagArgs(cmd, args[1:])
	cmd.SetArgs(normalized)
	// cobra's TraverseChildren routing hands an unrecognized command token to
	// the nearest group command with no error; that command then prints help
	// and exits 0, so a typo'd command silently reports success (issue #1043).
	// Catch it before executing so the process exits non-zero with a
	// diagnostic instead.
	if err := findUnknownCommand(args[1:]); err != nil {
		return err
	}
	return rejectEmptyBoolFlagValues(cmd, normalized)
}

func printVersionUpdateNotice(root *cobra.Command) {
	// Cobra handles --version internally and bypasses all hooks, so we print
	// the update notice here after the fact.
	if !root.Flags().Changed("version") {
		return
	}
	if versionDebugEnabled(root) {
		return
	}
	notice, _ := version.CheckForUpdate(version.GetVersion())
	if notice != "" {
		_, _ = fmt.Fprint(logger.ErrOut, notice)
	}
}

func versionDebugEnabled(root *cobra.Command) bool {
	// initialize() never runs for --version. Check the flag and KOSLI_DEBUG
	// directly, matching Viper's boolean environment coercion.
	if root.Flags().Changed("debug") {
		return true
	}
	enabled, _ := strconv.ParseBool(os.Getenv("KOSLI_DEBUG"))
	return enabled
}
