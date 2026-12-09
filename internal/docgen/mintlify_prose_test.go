package docgen

import (
	"strings"
	"testing"
)

func TestMintlifySynopsis(t *testing.T) {
	f := MintlifyFormatter{}
	meta := CommandMeta{
		Long:     "Report a ^snyk^ attestation.",
		UseLine:  "snyk [IMAGE-NAME] [flags]",
		Runnable: true,
	}
	got := f.Synopsis(meta)
	if !strings.Contains(got, "## Synopsis") {
		t.Error("expected Synopsis heading")
	}
	if !strings.Contains(got, "Report a `snyk` attestation.") {
		t.Error("expected carets replaced")
	}
}

func TestEscapeMintlifyProse(t *testing.T) {
	for _, tt := range proseEscapeCases() {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeMintlifyProse(tt.input)
			if got != tt.want {
				t.Errorf("escapeMintlifyProse(%q):\ngot:  %q\nwant: %q", tt.input, got, tt.want)
			}
		})
	}
}

type proseEscapeCase struct {
	name  string
	input string
	want  string
}

func proseEscapeCases() []proseEscapeCase {
	return []proseEscapeCase{
		{
			name:  "curly braces escaped",
			input: "Use {expression} here",
			want:  "Use \\{expression\\} here",
		},
		{
			name:  "uppercase angle brackets converted",
			input: "Use <IMAGE-NAME> as input",
			want:  "Use `IMAGE-NAME` as input",
		},
		{
			name:  "lowercase HTML tags preserved",
			input: "Use <a href=\"x\">link</a>",
			want:  "Use <a href=\"x\">link</a>",
		},
		{
			name:  "lowercase angle brackets with pipes converted",
			input: "Use <hours|days|weeks|months> for time",
			want:  "Use `hours|days|weeks|months` for time",
		},
		{
			name:  "uppercase angle brackets with pipes converted",
			input: "Format: <COMMIT_SHA1|ARTIFACT_FINGERPRINT>",
			want:  "Format: `COMMIT_SHA1|ARTIFACT_FINGERPRINT`",
		},
		{
			// A flag table cell arrives pipe-escaped (see escapeTableCell), and
			// the placeholder must still be recognised: leaving a raw <...> here
			// would reach the MDX build as a JSX tag.
			name:  "angle brackets with escaped pipes converted",
			input: `Use <hours\|days\|weeks\|months> for time`,
			want:  "Use `hours\\|days\\|weeks\\|months` for time",
		},
		{
			// angleBracketPattern is deliberately permissive: a placeholder it
			// fails to match is left as a raw <...> for the MDX build to choke
			// on, so malformed ones must still be escaped. Tightening the
			// pattern to describe only well-formed placeholders would trade a
			// cosmetically loose regex for a broken docs build.
			name:  "malformed placeholder still escaped",
			input: "Use <hours||days> and <hours|> here",
			want:  "Use `hours||days` and `hours|` here",
		},
		{
			name:  "lowercase single-word placeholders converted",
			input: "flowName@<fingerprint> or flowName:<commit_sha>",
			want:  "flowName@`fingerprint` or flowName:`commit_sha`",
		},
		{
			name:  "double curly braces escaped",
			input: "--jira-secondary-source ${{ github.head_ref }}",
			want:  "--jira-secondary-source $\\{\\{ github.head_ref \\}\\}",
		},
		{
			name:  "code fence content not escaped",
			input: "text ```\n{code}\n<FOO>\n``` more {text}",
			want:  "text ```\n{code}\n<FOO>\n``` more \\{text\\}",
		},
		{
			name:  "single-quoted URL converted to backtick code",
			input: "e.g. 'http://proxy-server-ip:proxy-port'",
			want:  "e.g. `http://proxy-server-ip:proxy-port`",
		},
		{
			name:  "single-quoted https URL converted to backtick code",
			input: "use 'https://example.com:8080/path'",
			want:  "use `https://example.com:8080/path`",
		},
		{
			name:  "non-URL single quotes left alone",
			input: "e.g. 'some text'",
			want:  "e.g. 'some text'",
		},
	}
}
