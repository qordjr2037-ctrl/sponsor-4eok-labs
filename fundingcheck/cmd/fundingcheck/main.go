// Command fundingcheck validates a GitHub FUNDING.yml and prints the sponsor URLs
// the Sponsor button will show.
//
//	go install github.com/qordjr2037-ctrl/sponsor-4eok-labs/fundingcheck/cmd/fundingcheck@latest
//	fundingcheck                 # finds .github/FUNDING.yml, FUNDING.yml or docs/FUNDING.yml
//	fundingcheck -online path    # also requests every resolved URL
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/qordjr2037-ctrl/sponsor-4eok-labs/fundingcheck"
)

func main() {
	online := flag.Bool("online", false, "request each resolved URL and report non-2xx/3xx answers")
	quiet := flag.Bool("q", false, "print problems only")
	flag.Parse()
	path := flag.Arg(0)
	if path == "" {
		for _, p := range []string{".github/FUNDING.yml", "FUNDING.yml", "docs/FUNDING.yml"} {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "fundingcheck: no FUNDING.yml found (looked in .github/, ./ and docs/)")
		os.Exit(2)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fundingcheck:", err)
		os.Exit(2)
	}
	res := fundingcheck.Check(string(b))
	name := filepath.ToSlash(path)
	if !*quiet {
		for _, l := range res.Links {
			fmt.Printf("%s:%d\t%s\t%s\n", name, l.Line, l.Key, l.URL)
		}
	}
	bad := !res.OK()
	for _, p := range res.Problems {
		fmt.Printf("%s: %s\n", name, p)
	}
	if *online {
		c := &http.Client{Timeout: 15 * time.Second}
		for _, l := range res.Links {
			resp, err := c.Get(l.URL)
			if err != nil {
				fmt.Printf("%s:%d: unreachable: %s: %v\n", name, l.Line, l.URL, err)
				bad = true
				continue
			}
			resp.Body.Close()
			if resp.StatusCode >= 400 {
				fmt.Printf("%s:%d: HTTP %d: %s\n", name, l.Line, resp.StatusCode, l.URL)
				bad = true
			}
		}
	}
	if bad {
		os.Exit(1)
	}
}
