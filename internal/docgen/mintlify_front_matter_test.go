package docgen

import (
	"strings"
	"testing"
)

func TestMintlifyFrontMatter(t *testing.T) {
	f := MintlifyFormatter{}
	meta := CommandMeta{Name: "kosli attest snyk", Summary: "Report a snyk attestation"}
	got := f.FrontMatter(meta)
	if !strings.Contains(got, `title: "kosli attest snyk"`) {
		t.Errorf("expected title, got:\n%s", got)
	}
	if !strings.Contains(got, `description: "Report a snyk attestation"`) {
		t.Errorf("expected description, got:\n%s", got)
	}
}

func TestMintlifyFrontMatterSanitizesDescription(t *testing.T) {
	f := MintlifyFormatter{}
	meta := CommandMeta{Name: "cmd", Summary: "Use ^foo^ with \"quotes\""}
	got := f.FrontMatter(meta)
	if !strings.Contains(got, "description: \"Use `foo` with 'quotes'\"") {
		t.Errorf("expected sanitized description, got:\n%s", got)
	}
}

func TestMintlifyFrontMatterTruncatesLongDescription(t *testing.T) {
	f := MintlifyFormatter{}
	long := strings.Repeat("a", 250)
	meta := CommandMeta{Name: "cmd", Summary: long}
	got := f.FrontMatter(meta)
	if !strings.Contains(got, "...") {
		t.Error("expected truncated description")
	}
}

func TestMintlifyFrontMatterBetaTag(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.FrontMatter(CommandMeta{Name: "kosli evaluate", Beta: true})
	if !strings.Contains(got, `tag: "BETA"`) {
		t.Errorf("expected BETA tag, got:\n%s", got)
	}
}

func TestMintlifyFrontMatterDeprecatedTag(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.FrontMatter(CommandMeta{Name: "kosli report artifact", Deprecated: true})
	if !strings.Contains(got, `tag: "DEPRECATED"`) {
		t.Errorf("expected DEPRECATED tag, got:\n%s", got)
	}
}

func TestMintlifyFrontMatterDeprecatedWinsOverBeta(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.FrontMatter(CommandMeta{Name: "cmd", Beta: true, Deprecated: true})
	if !strings.Contains(got, `tag: "DEPRECATED"`) || strings.Contains(got, `tag: "BETA"`) {
		t.Errorf("expected DEPRECATED to win, got:\n%s", got)
	}
}

func TestMintlifyFrontMatterHidden(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.FrontMatter(CommandMeta{Name: "kosli attest decision", Hidden: true})
	if !strings.Contains(got, "hidden: true") {
		t.Errorf("expected hidden: true, got:\n%s", got)
	}
}

func TestMintlifyFrontMatterNormalHasNoTagOrHidden(t *testing.T) {
	f := MintlifyFormatter{}
	got := f.FrontMatter(CommandMeta{Name: "kosli attest snyk"})
	if strings.Contains(got, "tag:") {
		t.Errorf("expected no tag for normal command, got:\n%s", got)
	}
	if strings.Contains(got, "hidden:") {
		t.Errorf("expected no hidden key for normal command, got:\n%s", got)
	}
}

func TestSanitizeDescription(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "carets to backticks",
			input: "Use ^foo^ bar",
			want:  "Use `foo` bar",
		},
		{
			name:  "quotes escaped",
			input: `Say "hello"`,
			want:  "Say 'hello'",
		},
		{
			name:  "truncation",
			input: strings.Repeat("x", 250),
			want:  strings.Repeat("x", 197) + "...",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeDescription(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeDescription(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
