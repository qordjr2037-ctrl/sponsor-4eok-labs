// Package fundingcheck parses and validates GitHub FUNDING.yml files
// and resolves every entry to the sponsor URL GitHub shows on the Sponsor button.
package fundingcheck

import (
	"bufio"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Platform describes one key GitHub accepts in FUNDING.yml.
type Platform struct {
	Key   string
	Max   int
	URL   string
	Check *regexp.Regexp
}

var (
	reUser     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	reGHUser   = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9]|-[A-Za-z0-9]){0,38}$`)
	reTidelift = regexp.MustCompile(`^(npm|pypi|rubygems|maven|packagist|nuget)/[^\s/][^\s]*$`)
	reThanks   = regexp.MustCompile(`^u/(gh|gl)/[A-Za-z0-9._-]+$`)
	reURL      = regexp.MustCompile(`^https?://[^\s]+$`)
)

// Platforms lists the keys documented at
// https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository
var Platforms = map[string]Platform{
	"github":           {"github", 4, "https://github.com/sponsors/%s", reGHUser},
	"patreon":          {"patreon", 1, "https://www.patreon.com/%s", reUser},
	"open_collective":  {"open_collective", 1, "https://opencollective.com/%s", reUser},
	"ko_fi":            {"ko_fi", 1, "https://ko-fi.com/%s", reUser},
	"tidelift":         {"tidelift", 1, "https://tidelift.com/funding/github/%s", reTidelift},
	"community_bridge": {"community_bridge", 1, "https://crowdfunding.lfx.linuxfoundation.org/projects/%s", reUser},
	"liberapay":        {"liberapay", 1, "https://liberapay.com/%s", reUser},
	"issuehunt":        {"issuehunt", 1, "https://issuehunt.io/r/%s", reUser},
	"lfx_crowdfunding": {"lfx_crowdfunding", 1, "https://crowdfunding.lfx.linuxfoundation.org/projects/%s", reUser},
	"polar":            {"polar", 1, "https://polar.sh/%s", reUser},
	"buy_me_a_coffee":  {"buy_me_a_coffee", 1, "https://buymeacoffee.com/%s", reUser},
	"thanks_dev":       {"thanks_dev", 1, "https://thanks.dev/%s", reThanks},
	"custom":           {"custom", 4, "%s", reURL},
}

// Link is one resolved sponsor destination.
type Link struct {
	Key   string
	Value string
	URL   string
	Line  int
}

// Problem is a validation finding. Error problems make the Sponsor button
// drop the entry or fail to render.
type Problem struct {
	Line    int
	Key     string
	Message string
	Error   bool
}

func (p Problem) String() string {
	lvl := "warning"
	if p.Error {
		lvl = "error"
	}
	if p.Line > 0 {
		return fmt.Sprintf("line %d: %s: %s: %s", p.Line, lvl, p.Key, p.Message)
	}
	return fmt.Sprintf("%s: %s: %s", lvl, p.Key, p.Message)
}

// Result holds the outcome of Check.
type Result struct {
	Links    []Link
	Problems []Problem
}

// OK reports whether no error-level problem was found.
func (r Result) OK() bool {
	for _, p := range r.Problems {
		if p.Error {
			return false
		}
	}
	return true
}

// Check parses FUNDING.yml content and validates it.
func Check(src string) Result {
	var res Result
	seen := map[string]int{}
	sc := bufio.NewScanner(strings.NewReader(src))
	n := 0
	var listKey string
	var listLine int
	var listVals []string
	flush := func() {
		if listKey != "" {
			add(&res, listKey, listVals, listLine)
			listKey, listVals = "", nil
		}
	}
	for sc.Scan() {
		n++
		raw := strings.TrimRight(sc.Text(), " \t\r")
		line := stripComment(raw)
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.Contains(raw, "\t") && strings.HasPrefix(raw, "\t") {
			res.Problems = append(res.Problems, Problem{n, "yaml", "tab indentation is not valid YAML", true})
			continue
		}
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "- ") || t == "-" {
			if listKey == "" {
				res.Problems = append(res.Problems, Problem{n, "yaml", "list item without a key", true})
				continue
			}
			listVals = append(listVals, unquote(strings.TrimSpace(strings.TrimPrefix(t, "-"))))
			continue
		}
		flush()
		i := strings.Index(t, ":")
		if i <= 0 {
			res.Problems = append(res.Problems, Problem{n, "yaml", "expected key: value", true})
			continue
		}
		key := strings.TrimSpace(t[:i])
		val := strings.TrimSpace(t[i+1:])
		if prev, ok := seen[key]; ok {
			res.Problems = append(res.Problems, Problem{n, key, fmt.Sprintf("duplicate key (first on line %d); GitHub keeps only one", prev), true})
		}
		seen[key] = n
		if _, ok := Platforms[key]; !ok {
			res.Problems = append(res.Problems, Problem{n, key, "unknown platform key; supported: " + strings.Join(Keys(), ", "), true})
			continue
		}
		switch {
		case val == "" || val == "~" || val == "null" || val == "''" || val == "\"\"":
			listKey, listLine = key, n
		case strings.HasPrefix(val, "["):
			if !strings.HasSuffix(val, "]") {
				res.Problems = append(res.Problems, Problem{n, key, "unterminated [ list", true})
				continue
			}
			add(&res, key, splitFlow(val[1:len(val)-1]), n)
		default:
			if key == "custom" && strings.Contains(val, "://") && !isQuoted(val) {
				res.Problems = append(res.Problems, Problem{n, key, "quote URLs that contain ':' (\"https://...\") so YAML keeps them as one string", false})
			}
			add(&res, key, []string{unquote(val)}, n)
		}
	}
	flush()
	if len(res.Links) == 0 {
		res.Problems = append(res.Problems, Problem{0, "file", "no funding links; GitHub will not show a Sponsor button", true})
	}
	return res
}

// Keys returns the supported platform keys in sorted order.
func Keys() []string {
	k := make([]string, 0, len(Platforms))
	for key := range Platforms {
		k = append(k, key)
	}
	sort.Strings(k)
	return k
}

func add(res *Result, key string, vals []string, line int) {
	p := Platforms[key]
	clean := vals[:0]
	for _, v := range vals {
		if v != "" {
			clean = append(clean, v)
		}
	}
	if len(clean) == 0 {
		return
	}
	if len(clean) > p.Max {
		res.Problems = append(res.Problems, Problem{line, key, fmt.Sprintf("%d values, GitHub accepts at most %d", len(clean), p.Max), true})
	}
	for _, v := range clean {
		if !p.Check.MatchString(v) {
			msg := "invalid value " + quote(v)
			if key == "custom" {
				msg += "; use a full http:// or https:// URL"
			} else if strings.Contains(v, "://") {
				msg += "; use the username, not a URL"
			}
			res.Problems = append(res.Problems, Problem{line, key, msg, true})
			continue
		}
		u := v
		if key != "custom" {
			u = fmt.Sprintf(p.URL, v)
		}
		res.Links = append(res.Links, Link{key, v, u, line})
	}
}

func stripComment(s string) string {
	inS, inD := false, false
	for i, c := range s {
		switch c {
		case '\'':
			if !inD {
				inS = !inS
			}
		case '"':
			if !inS {
				inD = !inD
			}
		case '#':
			if !inS && !inD && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
				return s[:i]
			}
		}
	}
	return s
}

func splitFlow(s string) []string {
	var out []string
	var b strings.Builder
	inS, inD := false, false
	for _, c := range s {
		switch {
		case c == '\'' && !inD:
			inS = !inS
			b.WriteRune(c)
		case c == '"' && !inS:
			inD = !inD
			b.WriteRune(c)
		case c == ',' && !inS && !inD:
			out = append(out, unquote(strings.TrimSpace(b.String())))
			b.Reset()
		default:
			b.WriteRune(c)
		}
	}
	if strings.TrimSpace(b.String()) != "" {
		out = append(out, unquote(strings.TrimSpace(b.String())))
	}
	return out
}

func isQuoted(s string) bool {
	return len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\''))
}

func unquote(s string) string {
	if isQuoted(s) {
		return s[1 : len(s)-1]
	}
	return s
}

func quote(s string) string { return "\"" + s + "\"" }
