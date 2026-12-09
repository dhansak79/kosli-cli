package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/stretchr/testify/require"
)

func (suite *CliUtilsTestSuite) TestLoadUserData() {
	type args struct {
		filename string
		content  string
		create   bool
	}
	for _, t := range []struct {
		name        string
		args        args
		expectError bool
	}{
		{
			name: "a valid JSON file with an object.",
			args: args{
				filename: "test1.json",
				content:  "{\"key\": \"value\"}",
				create:   true,
			},
			expectError: false,
		},
		{
			name: "a valid JSON file with a list.",
			args: args{
				filename: "test_list.json",
				content:  "[{\"key\": \"value\"}]",
				create:   true,
			},
			expectError: false,
		},
		{
			name: "a not valid JSON file.",
			args: args{
				filename: "test2.json",
				content:  "No json",
				create:   true,
			},
			expectError: true,
		},
		{
			name: "a non existing file returns an error.",
			args: args{
				filename: "test2.json",
				content:  "No json",
				create:   false,
			},
			expectError: true,
		},
	} {
		suite.Run(t.name, func() {
			tmpDir, err := os.MkdirTemp("", "testDir")
			require.NoError(suite.T(), err, "error creating a temporary test directory")
			defer func() {
				if err := os.RemoveAll(tmpDir); err != nil {
					require.NoError(suite.T(), err, "failed to remove temp dir %s", tmpDir)
				}
			}()

			if t.args.create {
				testFile, err := os.Create(filepath.Join(tmpDir, t.args.filename))
				require.NoErrorf(suite.T(), err, "error creating test file %s", t.args.filename)

				_, err = testFile.Write([]byte(t.args.content))
				require.NoErrorf(suite.T(), err, "error writing content to test file %s", t.args.filename)
			}

			_, err = LoadJsonData(filepath.Join(tmpDir, t.args.filename))
			if t.expectError {
				require.Errorf(suite.T(), err, "TestLoadUserData: error was expected but got none.")
			} else {
				require.NoErrorf(suite.T(), err, "TestLoadUserData: got an error but was not expecting one:  %v", err)
			}
		})
	}
}

func (suite *CliUtilsTestSuite) TestLoadJsonDataNumbers() {
	for _, t := range []struct {
		name    string
		content string
		want    string
		wantErr string
	}{
		{
			name:    "an integer beyond 2^53 is sent exactly",
			content: `{"i": 12345678901234567890}`,
			want:    `{"i":12345678901234567890}`,
		},
		{
			name:    "a negative integer beyond 2^53 nested in a list is sent exactly",
			content: `[{"i": [-9007199254740993]}]`,
			want:    `[{"i":[-9007199254740993]}]`,
		},
		{
			name:    "an integer beyond 64 bits is sent exactly",
			content: `{"i": 123456789012345678901234567890}`,
			want:    `{"i":123456789012345678901234567890}`,
		},
		{
			name:    "a whole-number decimal is sent as an integer",
			content: `{"f": 1.0}`,
			want:    `{"f":1}`,
		},
		{
			name:    "an exponent is sent expanded",
			content: `{"e": 1e2}`,
			want:    `{"e":100}`,
		},
		{
			name:    "a decimal is sent with float64 precision",
			content: `{"f": 0.12345678901234567890}`,
			want:    `{"f":0.12345678901234568}`,
		},
		{
			name:    "a decimal keeps its value",
			content: `{"f": -1.50}`,
			want:    `{"f":-1.5}`,
		},
		{
			name:    "a number beyond float64 is an error",
			content: `{"a": [{"f": 1e400}]}`,
			wantErr: "data.json: number 1e400 does not fit in a float64",
		},
	} {
		suite.Run(t.name, func() {
			path := filepath.Join(suite.T().TempDir(), "data.json")
			require.NoError(suite.T(), os.WriteFile(path, []byte(t.content), 0o600))

			data, err := LoadJsonData(path)
			if t.wantErr != "" {
				require.ErrorContains(suite.T(), err, t.wantErr)
				return
			}
			require.NoError(suite.T(), err)

			got, err := json.Marshal(data)
			require.NoError(suite.T(), err)
			require.Equal(suite.T(), t.want, string(got))
		})
	}
}

// No filepath means the caller has nothing to send. Returning nil is what lets
// omitempty keep the key out of the payload, so the CLI behaves like an API
// client that omits the field rather than one that sends an empty object.
func (suite *CliUtilsTestSuite) TestLoadOptionalJsonDataWithNoFilepath() {
	data, err := LoadOptionalJsonData("")

	require.NoError(suite.T(), err)
	require.Nil(suite.T(), data)
}

// A file holding JSON null carries no document to send, so it unmarshals to
// nil and omitempty keeps the key out of the payload. The trail's stored
// user_data is left alone, which is what the API does with an explicit null
// too: the server excludes a None before it looks for the field.
func (suite *CliUtilsTestSuite) TestLoadOptionalJsonDataWithANullDocument() {
	data, err := LoadOptionalJsonData("testdata/user-data-null.json")

	require.NoError(suite.T(), err)
	require.Nil(suite.T(), data)
}
