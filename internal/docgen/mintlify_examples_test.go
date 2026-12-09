package docgen

import (
	"strings"
	"testing"
)

func TestMintlifyExampleUseCases(t *testing.T) {
	f := MintlifyFormatter{}
	example := "# report a snyk attestation\nkosli attest snyk foo"
	got := f.ExampleUseCases("kosli attest snyk", example)
	if !strings.Contains(got, "<AccordionGroup>") {
		t.Error("expected AccordionGroup component")
	}
	if !strings.Contains(got, `<Accordion title="report a snyk attestation">`) {
		t.Error("expected Accordion with title")
	}
	if !strings.Contains(got, "</AccordionGroup>") {
		t.Error("expected closing AccordionGroup")
	}
	if strings.Contains(got, "https://docs.kosli.com") {
		t.Error("expected bare docs.kosli.com URLs to be linkified")
	}
}

func TestMintlifyExampleUseCasesEscapesQuotesInTitle(t *testing.T) {
	f := MintlifyFormatter{}
	example := "# list controls whose name or identifier contains \"sdlc\":\nkosli list controls --search sdlc"
	got := f.ExampleUseCases("kosli list controls", example)
	if !strings.Contains(got, `<Accordion title="list controls whose name or identifier contains 'sdlc'">`) {
		t.Errorf("expected double quotes in title to be replaced with single quotes, got:\n%s", got)
	}
	if strings.Contains(got, `contains "sdlc"`) {
		t.Errorf("expected no raw double quotes inside the title attribute, got:\n%s", got)
	}
}

func TestMintlifyExampleUseCasesReplacesCaretsInTitle(t *testing.T) {
	f := MintlifyFormatter{}
	example := "# create a type with schema and ^jq^ evaluation rules:\nkosli create attestation-type foo"
	got := f.ExampleUseCases("kosli create attestation-type", example)
	if !strings.Contains(got, "<Accordion title=\"create a type with schema and `jq` evaluation rules\">") {
		t.Errorf("expected carets in title to be replaced with backticks, got:\n%s", got)
	}
	if strings.Contains(got, "^jq^") {
		t.Errorf("expected no raw carets inside the title attribute, got:\n%s", got)
	}
}

func TestMintlifyExampleUseCasesKeepsCaretsInExampleBody(t *testing.T) {
	f := MintlifyFormatter{}
	example := "# filter lines starting with foo:\nkosli list flows | grep '^foo'"
	got := f.ExampleUseCases("kosli list flows", example)
	if !strings.Contains(got, "grep '^foo'") {
		t.Errorf("expected carets in the shell example body to be left alone, got:\n%s", got)
	}
}
