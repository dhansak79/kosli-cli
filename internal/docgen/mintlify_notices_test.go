package docgen

import (
	"strings"
	"testing"
)

func TestMintlifyBetaWarning(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.BetaWarning("kosli evaluate")
	if !strings.Contains(got, `import CliBetaNotice from "/snippets/cli-beta-notice.mdx";`) {
		t.Errorf("expected beta snippet import, got:\n%s", got)
	}
	if !strings.Contains(got, "<CliBetaNotice />") {
		t.Errorf("expected beta snippet component, got:\n%s", got)
	}
	if strings.Contains(got, "<Warning>") {
		t.Errorf("notice prose should live in the snippet, not the generator, got:\n%s", got)
	}
}

func TestMintlifyTutorialTip(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.TutorialTip("https://docs.kosli.com/tutorials/snyk")
	if !strings.Contains(got, "<Tip>") || !strings.Contains(got, "</Tip>") {
		t.Errorf("expected Tip component, got:\n%s", got)
	}
	if !strings.Contains(got, "[tutorial](https://docs.kosli.com/tutorials/snyk)") {
		t.Errorf("expected markdown link to tutorial URL, got:\n%s", got)
	}
}

func TestMintlifyDeprecatedWarning(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.DeprecatedWarning("kosli snapshot server", "use 'kosli snapshot paths' instead")
	if !strings.Contains(got, `import CliDeprecatedNotice from "/snippets/cli-deprecated-notice.mdx";`) {
		t.Errorf("expected deprecated snippet import, got:\n%s", got)
	}
	if !strings.Contains(got, "<CliDeprecatedNotice />") {
		t.Errorf("expected deprecated snippet component, got:\n%s", got)
	}
	if !strings.Contains(got, "use 'kosli snapshot paths' instead") {
		t.Errorf("expected migration message as plain text, got:\n%s", got)
	}
	if strings.Contains(got, "<Warning>") {
		t.Errorf("notice prose should live in the snippet, not the generator, got:\n%s", got)
	}
}

func TestMintlifyDeprecatedWarningEmptyMessage(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.DeprecatedWarning("cmd", "")
	if !strings.Contains(got, "<CliDeprecatedNotice />") {
		t.Errorf("expected snippet component, got:\n%s", got)
	}
}
