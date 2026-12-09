package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
)

// RequireFlags declares a list of flags as required for a given command
func RequireFlags(cmd *cobra.Command, names flagNames) error {
	for _, name := range names {
		defaultValue := cmd.Flags().Lookup(name).DefValue
		if defaultValue == "" || defaultValue == "[]" {
			err := cobra.MarkFlagRequired(cmd.Flags(), name)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// DeprecateFlags declares a list of flags as deprecated for a given command
func DeprecateFlags(cmd *cobra.Command, flags map[string]string) error {
	for name, message := range flags {
		err := cmd.Flags().MarkDeprecated(name, message)
		if err != nil {
			return err
		}
	}
	return nil
}

// MuXRequiredFlags returns an error if more than one or none (if atLeastOne is true) of
// mutually-exclusive required flags are set
func MuXRequiredFlags(cmd *cobra.Command, names flagNames, atLeastOne bool) error {
	flagsSet := 0
	for _, name := range names {
		if !cmd.Flags().Lookup(name).Changed {
			continue
		}
		flagsSet++
		if flagsSet > 1 {
			return fmt.Errorf("only one of %s is allowed", names)
		}
	}
	if atLeastOne && flagsSet == 0 {
		return fmt.Errorf("at least one of %s is required", names)
	}
	return nil
}

// ConditionallyRequiredFlags checks that "requiredFlagName" must be set, and ONLY allowed to be set
// when "conditionFlagName" is set
func ConditionallyRequiredFlags(cmd *cobra.Command, requiredFlagName, conditionFlagName string) error {
	conditionFlag := cmd.Flags().Lookup(conditionFlagName)
	requiredFlag := cmd.Flags().Lookup(requiredFlagName)
	if conditionFlag == nil {
		return fmt.Errorf("failed to configure conditionally required flags [%s]. The flag is not defined for this command", conditionFlagName)
	}
	if requiredFlag == nil {
		return fmt.Errorf("failed to configure conditionally required flags [%s]. The flag is not defined for this command", requiredFlagName)
	}

	if conditionFlag.Changed && !requiredFlag.Changed {
		return fmt.Errorf("flag --%s is required when flag --%s is set", requiredFlagName, conditionFlagName)
	}

	if !conditionFlag.Changed && requiredFlag.Changed {
		return fmt.Errorf("flag --%s is only allowed when flag --%s is set", requiredFlagName, conditionFlagName)
	}

	return nil
}

func RequireAtLeastOneOfFlags(cmd *cobra.Command, names flagNames) error {
	flagsSet := 0
	for _, name := range names {
		flag := cmd.Flags().Lookup(name)
		if flag.Changed {
			flagsSet++
		}
	}
	if flagsSet == 0 {
		return fmt.Errorf("at least one of %s is required", names)
	}
	return nil
}

// flagNames formats a set of flag names for mutual exclusion or requirement errors.
type flagNames []string

func (names flagNames) String() string {
	formatted := make([]string, 0, len(names))
	for _, name := range names {
		formatted = append(formatted, "--"+name)
	}
	return strings.Join(formatted, ", ")
}

// RequireGlobalFlags validates that a set of global fields have been assigned a
// value. When the API token is required and none was given, the login stored
// by 'kosli login' for the host is used, if there is one. A dry run never uses
// it: refreshing a login would send its refresh token to Kosli.
func RequireGlobalFlags(global *GlobalOpts, fields []string) error {
	if err := useLoginForRequiredToken(global, fields); err != nil {
		return &storedLoginError{err}
	}

	options := reflect.ValueOf(*global)
	for _, name := range fields {
		field := options.FieldByName(name)
		if !field.IsValid() {
			continue
		}
		if field.Interface() == "" {
			return fmt.Errorf("%s is not set", GetFlagFromVarName(name))
		}
	}
	return nil
}

func useLoginForRequiredToken(global *GlobalOpts, fields []string) error {
	if global.ApiToken != "" || global.DryRun {
		return nil
	}
	if !slices.Contains(fields, "ApiToken") {
		return nil
	}
	return useStoredLogin(global)
}

// GetFlagFromVarName returns a POSIX cmd flag from a camelCase variable name
func GetFlagFromVarName(varName string) string {
	if varName == "" {
		return ""
	}
	result := "--"
	for pos, char := range varName {
		if pos == 0 {
			result += string(unicode.ToLower(char))
			continue
		}
		if unicode.IsLetter(char) && unicode.IsUpper(char) {
			result += fmt.Sprintf("-%c", unicode.ToLower(char))
		} else {
			result += string(char)
		}
	}
	return result
}

// ValidateSliceValues checks if all elements in the slice are one of the allowed values
func ValidateSliceValues(values []string, allowedValues map[string]struct{}) error {
	for _, value := range values {
		if _, ok := allowedValues[value]; !ok {
			return fmt.Errorf("%s is not an allowed value", value)
		}
	}
	return nil
}

// ErrorBeforePrintingUsage
func ErrorBeforePrintingUsage(cmd *cobra.Command, errMsg string) error {
	return fmt.Errorf(
		"%s\nUsage: %s",
		errMsg,
		cmd.UseLine(),
	)
}

// Custom error message instead of cobra.MaximumNArgs(1)
func CustomMaximumNArgs(max int, args []string) error {
	if len(args) > max {
		return fmt.Errorf("accepts at most 1 arg(s), received %v %v%s", len(args), args, BooleanArgsMessageLink(args))
	} else {
		return nil
	}
}

func BooleanArgsMessageLink(args []string) string {
	if slices.Contains(args, "true") || slices.Contains(args, "false") {
		return "\nSee https://docs.kosli.com/faq/#boolean-flags"
	} else {
		return ""
	}

}
