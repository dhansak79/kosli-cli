package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/kosli-dev/cli/internal/version"
	"github.com/spf13/cobra"
)

// buildFailedError reports a build command that failed or did not produce its
// artifact. kosli exits with code, even under --dry-run. msg, when set,
// replaces the default message.
type buildFailedError struct {
	code int
	msg  string
	err  error
}

func (e *buildFailedError) Error() string {
	if e.msg != "" {
		return e.msg
	}
	msg := fmt.Sprintf("build command failed with exit code %d", e.code)
	var exitErr *exec.ExitError
	if e.err != nil && !errors.As(e.err, &exitErr) {
		msg += ": " + e.err.Error()
	}
	return msg
}

func (e *buildFailedError) Unwrap() error { return e.err }

// buildExitCode returns the exit code of a failed build command wrapped in err.
func buildExitCode(err error) (int, bool) {
	var buildErr *buildFailedError
	if errors.As(err, &buildErr) {
		return buildErr.code, true
	}
	return 0, false
}

// enrichError prefixes err with the failing command's identity so users
// running scripts with several similar commands (e.g. two `kosli attest snyk`
// calls) can tell which invocation failed. It prepends the command path and,
// when present and non-empty, the --flow and --trail flag values. env-provided
// values (KOSLI_FLOW/KOSLI_TRAIL) are included too, since bindFlags sets them
// on the flag. It ends with cli-version= so support can reproduce errors on the
// exact build. Returns err unchanged when cmd or err is nil.
func enrichError(cmd *cobra.Command, err error) error {
	if cmd == nil || err == nil {
		return err
	}
	parts := []string{cmd.CommandPath()}
	for _, name := range []string{"flow", "trail"} {
		if f := cmd.Flags().Lookup(name); f != nil && f.Value.String() != "" {
			parts = append(parts, fmt.Sprintf("%s=%s", name, f.Value.String()))
		}
	}
	parts = append(parts, fmt.Sprintf("cli-version=%s", version.GetVersion()))
	return fmt.Errorf("[%s] %w", strings.Join(parts, " "), err)
}

func commandExecutionError(cmd, executedCmd *cobra.Command, args []string, err error) error {
	// cobra does not capture unknown/missing commands, see https://github.com/spf13/cobra/issues/706
	// so we handle this here until it is fixed in cobra
	if strings.Contains(err.Error(), "unknown flag:") {
		if handled, routingErr := reportSubcommandFlagError(cmd, args[1:]); handled {
			return routingErr
		}
	}

	err = storedLoginRejected(err)
	// --dry-run tolerates Kosli errors, but a failed build must never exit 0.
	if _, ok := buildExitCode(err); ok || !global.DryRun {
		return enrichError(executedCmd, err)
	}

	logger.Info("Error: %s", enrichError(executedCmd, err).Error())
	logger.Warn("Encountered an error but --dry-run is enabled. Exiting with 0 exit code.")
	return nil
}
