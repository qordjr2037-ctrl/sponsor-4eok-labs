# fundingcheck

Validate a GitHub `FUNDING.yml` before you push it, and see the exact sponsor URLs the **Sponsor** button will show.

GitHub silently drops entries it cannot read: a full URL where a username belongs (`ko_fi: https://ko-fi.com/me`), a fifth `github` username, an unknown key such as `paypal:`, or an unquoted custom URL inside a `[...]` list. `fundingcheck` reports each of these with its line number and exits non-zero, so it also works as a CI step.

## Run

```sh
npx fundingcheck                       # finds .github/FUNDING.yml, ./FUNDING.yml or docs/FUNDING.yml
npx fundingcheck path/to/FUNDING.yml
npx fundingcheck --online              # also requests each resolved URL and flags 4xx/5xx (Node 18+)
npx fundingcheck --json                # machine-readable result
npx fundingcheck -q                    # print problems only
```

No dependencies. Exit codes: `0` valid, `1` problems found, `2` file not found or unreadable.

## In CI (GitHub Actions)

```yaml
- run: npx --yes fundingcheck
```

## As a library

```js
const { check } = require('fundingcheck');
const res = check(fs.readFileSync('.github/FUNDING.yml', 'utf8'));
console.log(res.ok, res.links, res.problems);
```

## What it checks

| Key | Value | Limit | Resolved URL |
|---|---|---|---|
| `github` | GitHub username | 4 | https://github.com/sponsors/USER |
| `patreon` | username | 1 | https://www.patreon.com/USER |
| `open_collective` | slug | 1 | https://opencollective.com/SLUG |
| `ko_fi` | username | 1 | https://ko-fi.com/USER |
| `tidelift` | `npm`/`pypi`/`rubygems`/`maven`/`packagist`/`nuget` + `/package` | 1 | https://tidelift.com/funding/github/PLATFORM/PACKAGE |
| `community_bridge`, `lfx_crowdfunding` | project name | 1 | https://crowdfunding.lfx.linuxfoundation.org/projects/NAME |
| `liberapay` | username | 1 | https://liberapay.com/USER |
| `issuehunt` | username | 1 | https://issuehunt.io/r/USER |
| `polar` | organization | 1 | https://polar.sh/ORG |
| `buy_me_a_coffee` | username | 1 | https://buymeacoffee.com/USER |
| `thanks_dev` | `u/gh/USER` | 1 | https://thanks.dev/u/gh/USER |
| `custom` | full `http(s)://` URL | 4 | as written |

Also flagged: duplicate keys, tab indentation, list items without a key, and a file with no usable links (GitHub then shows no button). Source of the rules: GitHub Docs, "Displaying a sponsor button in your repository".

## Library

```go
res := fundingcheck.Check(string(data))
for _, l := range res.Links { fmt.Println(l.Key, l.URL) }
if !res.OK() { /* res.Problems */ }
```

## Sponsor

This tool is free and MIT-licensed. If it saved you a broken Sponsor button, you can support it and the other free 4eok Labs tools: https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/

- One-time, any amount: https://buy.polar.sh/polar_cl_sHPIAUF5R5MIqMypZmJwQc00aKZdHk4aOCTpa02HbWm
- Monthly, USD 3: https://buy.polar.sh/polar_cl_8TdlecxqVBSYt0Y8XQAPVZ4oyYoDKxMzmCHLc2wepeS

A Go version of the same checker: [pkg.go.dev/github.com/qordjr2037-ctrl/sponsor-4eok-labs/fundingcheck](https://pkg.go.dev/github.com/qordjr2037-ctrl/sponsor-4eok-labs/fundingcheck).

## Sponsor

fundingcheck is free and MIT-licensed. If it saved you a broken Sponsor button, you can [sponsor once](https://buy.polar.sh/polar_cl_sHPIAUF5R5MIqMypZmJwQc00aKZdHk4aOCTpa02HbWm) (from USD 1) or [monthly](https://buy.polar.sh/polar_cl_8TdlecxqVBSYt0Y8XQAPVZ4oyYoDKxMzmCHLc2wepeS) via Polar. `npm fund` shows the same links.
