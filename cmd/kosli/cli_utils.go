package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/xeonx/timeago"
	"golang.org/x/term"
)

type ansiCode string

// ANSI style codes for terminal output. Pass one or more of these to style().
const (
	ansiReset ansiCode = "\033[0m"
	ansiBold  ansiCode = "\033[1m"

	// standard foreground colors
	ansiBlack   ansiCode = "\033[30m"
	ansiRed     ansiCode = "\033[31m"
	ansiGreen   ansiCode = "\033[32m"
	ansiYellow  ansiCode = "\033[33m"
	ansiBlue    ansiCode = "\033[34m"
	ansiMagenta ansiCode = "\033[35m"
	ansiCyan    ansiCode = "\033[36m"
	ansiWhite   ansiCode = "\033[37m"

	// bright foreground colors
	ansiBrightBlack   ansiCode = "\033[90m"
	ansiBrightRed     ansiCode = "\033[91m"
	ansiBrightGreen   ansiCode = "\033[92m"
	ansiBrightYellow  ansiCode = "\033[93m"
	ansiBrightBlue    ansiCode = "\033[94m"
	ansiBrightMagenta ansiCode = "\033[95m"
	ansiBrightCyan    ansiCode = "\033[96m"
	ansiBrightWhite   ansiCode = "\033[97m"
)

// styleEnabled reports whether ANSI styling should be applied to out:
// only when out is an interactive terminal and NO_COLOR is not set.
func styleEnabled(out io.Writer) bool {
	if _, noColor := os.LookupEnv("NO_COLOR"); noColor {
		return false
	}
	f, ok := out.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// style wraps s in the given ANSI codes (bold, colors, ...) when styling is
// enabled for out, otherwise returns s unchanged. Multiple codes can be
// combined, e.g. style(out, s, ansiBold, ansiRed); a single reset closes them.
func style(out io.Writer, s string, codes ...ansiCode) string {
	if len(codes) == 0 || !styleEnabled(out) {
		return s
	}
	var styled strings.Builder
	for _, code := range codes {
		styled.WriteString(string(code))
	}
	styled.WriteString(s)
	styled.WriteString(string(ansiReset))
	return styled.String()
}

// confirmDeletion prints prompt (which carries no trailing newline, so the
// answer is typed on the same line) and reports whether the answer is an
// affirmative "y"/"yes" (case-insensitive). A typed "n", any other word, or a
// bare Enter is a refusal and returns (false, nil).
//
// Reaching EOF with nothing read means there was nobody to ask — stdin is not
// interactive — which is an error, not a refusal. Treating it as a refusal made
// the delete commands exit 0 without deleting anything, so a pipeline could not
// tell that the deletion had not happened (issue #1056).
//
// Blank-looking input therefore splits on whether an answer was submitted at
// all, not on what it contains: a blank line terminated by a newline (`printf
// ' \n'`) is a deliberate refusal and exits 0, while blank input terminated by
// EOF (`printf ' '`) is no submission at all and errors.
func confirmDeletion(prompt string, in io.Reader) (bool, error) {
	logger.Print("%s", prompt)

	answer, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	// ReadString returns io.EOF together with any bytes read before it, so a
	// final line without a trailing newline (printf 'y' | kosli delete ...) is
	// still a real answer; only an empty read means nobody answered.
	if err == io.EOF && strings.TrimSpace(answer) == "" {
		return false, fmt.Errorf("cannot confirm deletion: stdin is not interactive, re-run with --assume-yes to delete without confirmation")
	}

	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", nil
}

// tabFormattedPrint prints data in a tabular format. Takes header titles in a string slice
// and rows as a slice of strings
func tabFormattedPrint(out io.Writer, header tableHeader, rows []string) {
	w := new(tabwriter.Writer)

	// Format in tab-separated columns with a tab stop of 8.
	w.Init(out, 5, 12, 2, ' ', 0)
	if err := header.print(w); err != nil {
		logger.Warn("failed to write table header: %v", err)
	}
	for _, row := range rows {
		if _, err := fmt.Fprintln(w, row); err != nil {
			logger.Warn("failed to write table row: %v", err)
		}
	}
	if err := w.Flush(); err != nil {
		logger.Warn("failed to flush table output: %v", err)
	}
}

type tableHeader []string

func (header tableHeader) print(out io.Writer) error {
	if len(header) == 0 {
		return nil
	}
	_, err := fmt.Fprintln(out, strings.Join(header, "\t"))
	return err
}

// timeagoEnglish returns a copy of timeago.English, which is package state, so
// each caller can adjust its own copy without changing the output of the others.
func timeagoEnglish() timeago.Config {
	cfg := timeago.English
	cfg.Max = 36 * timeago.Month
	return cfg
}

// formattedTimestamp formats a float timestamp into something like "Mon, 22 Aug 2022 11:34:59 CEST • 10 days ago"
// time is formatted using RFC1123
func formattedTimestamp(timestamp any, short bool) (string, error) {
	// API timestamps can be numbers or numeric strings. An absent timestamp
	// may also be represented by an empty json.Number.
	if timestamp == nil || timestamp == json.Number("") {
		return "N/A", nil
	}
	seconds, err := parseUnixSeconds(timestamp)
	if err != nil {
		return "", err
	}

	unixTime := timestampForOutput(seconds)
	shortFormat := unixTime.Format(time.RFC1123)
	if short {
		return shortFormat, nil
	}
	return fmt.Sprintf("%s \u2022 %s", shortFormat, timeagoEnglish().Format(unixTime)), nil
}

func parseUnixSeconds(timestamp any) (int64, error) {
	switch value := timestamp.(type) {
	case int64:
		return value, nil
	case float64:
		return int64(value), nil
	case json.Number:
		return parseUnixSeconds(value.String())
	case string:
		number, err := strconv.ParseFloat(value, 64)
		return int64(number), err
	default:
		return 0, fmt.Errorf("unsupported timestamp type %s", value)
	}
}

func timestampForOutput(seconds int64) time.Time {
	if _, inTests := os.LookupEnv("KOSLI_TESTS"); !inTests {
		return time.Unix(seconds, 0)
	}
	// Use a fixed time for golden output and UTC in all test runs.
	if _, testingThisFunc := os.LookupEnv("KOSLI_TESTS_FORMATTED_TIMESTAMP"); !testingThisFunc {
		seconds = 1452902400
	}
	return time.Unix(seconds, 0).UTC()
}

// prefixEachLine adds a prefix string to each line in a string except the first line
// new lines are skipped
func prefixEachLine(multilineString, prefix string) string {
	lines := strings.Split(multilineString, "\n")
	for i := 1; i < len(lines); i++ {
		if lines[i] != "" {
			lines[i] = prefix + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}
