package main

import (
	"fmt"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (suite *CliUtilsTestSuite) TestRequireGlobalFlags() {
	type args struct {
		global *GlobalOpts
		fields []string
	}
	for _, t := range []struct {
		name        string
		args        args
		expectError bool
	}{
		{
			name: "Required fields are set.",
			args: args{
				global: &GlobalOpts{
					ApiToken: "secret",
					Org:      "test",
				},
				fields: []string{"ApiToken", "Org"},
			},
			expectError: false,
		},
		{
			name: "Required fields are not set.",
			args: args{
				global: &GlobalOpts{
					Org: "test",
				},
				fields: []string{"ApiToken", "Org"},
			},
			expectError: true,
		},
	} {
		suite.Run(t.name, func() {
			err := RequireGlobalFlags(t.args.global, t.args.fields)
			if t.expectError {
				require.Errorf(suite.T(), err, "TestRequireGlobalFlags: error was expected but got none.")
			} else {
				require.NoErrorf(suite.T(), err, "TestRequireGlobalFlags: got an error but was not expecting one:  %v", err)
			}
		})
	}
}

func (suite *CliUtilsTestSuite) TestGetFlagFromVarName() {
	for _, t := range []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "camel case var name is converted to a cmd flag name.",
			input: "ApiToken",
			want:  "--api-token",
		},
		{
			name:  "empty string returns empty string.",
			input: "",
			want:  "",
		},
		{
			name:  "one letter input returns --<letter>.",
			input: "A",
			want:  "--a",
		},
	} {
		suite.Run(t.name, func() {
			actual := GetFlagFromVarName(t.input)
			assert.Equal(suite.T(), t.want, actual, fmt.Sprintf("TestGetFlagFromVarName: %s , got: %v -- want: %v", t.name, actual, t.want))
		})
	}
}

func (suite *CliUtilsTestSuite) TestMuXRequiredFlags() {
	tests := []struct {
		name       string
		flagNames  []string
		atLeastOne bool
		wantErr    bool
		setFlags   int
	}{
		{
			name:      "you can't set both mutually exclusive flags",
			flagNames: []string{"flag1", "flag2"},
			wantErr:   true,
			setFlags:  2,
		},
		{
			name:       "you can set one of TWO mutually exclusive flags when one is strictly required",
			flagNames:  []string{"flag1", "flag2", "flag3"},
			setFlags:   1,
			atLeastOne: true,
		},
		{
			name:       "it is okay to not set any of TWO mutually exclusive flags when atLeastOne is false",
			flagNames:  []string{"flag1", "flag2"},
			setFlags:   0,
			atLeastOne: false,
		},
		{
			name:      "you can set one of THREE mutually exclusive flags",
			flagNames: []string{"flag1", "flag2", "flag3"},
			setFlags:  1,
		},
		{
			name:      "you can't set all mutually exclusive flags",
			flagNames: []string{"flag1", "flag2", "flag3"},
			wantErr:   true,
			setFlags:  3,
		},
		{
			name:      "you can't set more than one of mutually exclusive flags",
			flagNames: []string{"flag1", "flag2", "flag3"},
			wantErr:   true,
			setFlags:  2,
		},
		{
			name:       "an error is returned when none of the mutually exclusive flags are set",
			flagNames:  []string{"flag1", "flag2"},
			wantErr:    true,
			setFlags:   0,
			atLeastOne: true,
		},
	}
	for _, t := range tests {
		suite.Run(t.name, func() {
			cmd := &cobra.Command{}
			var var1, var2, var3 string
			cmd.Flags().StringVar(&var1, "flag1", "", "")
			cmd.Flags().StringVar(&var2, "flag2", "", "")
			cmd.Flags().StringVar(&var3, "flag3", "", "")

			for i := 0; i < t.setFlags; i++ {
				cmd.Flags().Lookup(t.flagNames[i]).Changed = true
			}
			err := MuXRequiredFlags(cmd, t.flagNames, t.atLeastOne)
			if t.wantErr {
				require.Error(suite.T(), err)
			} else {
				require.NoError(suite.T(), err)
			}
		})
	}
}

func (suite *CliUtilsTestSuite) TestConditionallyRequiredFlags() {
	tests := []struct {
		name     string
		wantErr  bool
		setFlags []string
	}{
		{
			name:     "okay when required and condition are set",
			setFlags: []string{"required", "condition"},
		},
		{
			name:     "okay when NEITHER required nor condition are set",
			setFlags: []string{},
		},
		{
			name:     "fails when required is NOT set and condition is set",
			setFlags: []string{"condition"},
			wantErr:  true,
		},
		{
			name:     "fails when required is set and condition is NOT set",
			setFlags: []string{"required"},
			wantErr:  true,
		},
	}
	for _, t := range tests {
		suite.Run(t.name, func() {
			cmd := &cobra.Command{}
			var var1, var2 string
			cmd.Flags().StringVar(&var1, "required", "", "")
			cmd.Flags().StringVar(&var2, "condition", "", "")

			for _, flagName := range t.setFlags {
				cmd.Flags().Lookup(flagName).Changed = true
			}
			err := ConditionallyRequiredFlags(cmd, "required", "condition")
			if t.wantErr {
				require.Error(suite.T(), err)
			} else {
				require.NoError(suite.T(), err)
			}
		})
	}
}

func TestValidateSliceValues(t *testing.T) {
	tests := []struct {
		name          string
		values        []string
		allowedValues map[string]struct{}
		wantErr       bool
	}{
		{
			name:          "allowed values do not cause an error",
			values:        []string{"author", "branch"},
			allowedValues: allowedCommitRedactionValues,
		},
		{
			name:          "not allowed values cause an error",
			values:        []string{"author", "foo"},
			allowedValues: allowedCommitRedactionValues,
			wantErr:       true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateSliceValues(tt.values, tt.allowedValues); (err != nil) != tt.wantErr {
				t.Errorf("ValidateSliceValues() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
