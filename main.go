// Command httpstatus displays information about HTTP status codes.
package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// version is set by GoReleaser at build time.
var version = "dev"

const usage = `Usage: httpstatus [CODE | PREFIX | KEYWORD]

  httpstatus          list every status code
  httpstatus 403      show the message for 403
  httpstatus 4        list codes starting with 4
  httpstatus 40       list codes starting with 40
  httpstatus bad      list codes whose message matches "bad" (case-insensitive regexp)

Options:
  -h, --help          show this help
  -v, --version       show the version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if len(args) == 0 {
		for _, s := range statuses {
			printStatus(stdout, s)
		}
		return 0
	}

	key := args[0]
	switch key {
	case "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "-v", "--version":
		fmt.Fprintf(stdout, "httpstatus %s\n", version)
		return 0
	}

	// httpstatus 403
	if s, ok := lookup(key); ok {
		fmt.Fprintln(stdout, message(s))
		return 0
	}

	// httpstatus 4, httpstatus 40
	if key[0] >= '1' && key[0] <= '5' {
		for _, s := range statuses {
			if strings.HasPrefix(strconv.Itoa(s.Code), key) {
				printStatus(stdout, s)
			}
		}
		return 0
	}

	// httpstatus bad, httpstatus Forbidden
	re, err := regexp.Compile("(?i)" + key)
	if err != nil {
		re = regexp.MustCompile("(?i)" + regexp.QuoteMeta(key))
	}
	for _, s := range statuses {
		if re.MatchString(message(s)) {
			printStatus(stdout, s)
		}
	}
	return 0
}

func lookup(key string) (Status, bool) {
	code, err := strconv.Atoi(key)
	if err != nil || strconv.Itoa(code) != key {
		return Status{}, false
	}
	for _, s := range statuses {
		if s.Code == code {
			return s, true
		}
	}
	return Status{}, false
}

func message(s Status) string {
	return strings.Join(s.Messages, "; ")
}

func printStatus(w io.Writer, s Status) {
	fmt.Fprintf(w, "%d %s\n", s.Code, message(s))
}
