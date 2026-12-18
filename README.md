# FUNDING.yml validator, checker and generator

Check a GitHub `.github/FUNDING.yml` the way the **Sponsor** button reads it, and see the exact sponsor URLs it will show. GitHub drops entries it cannot read without any error: a full URL where a username belongs (`ko_fi: https://ko-fi.com/me`), a fifth `github` username, an unknown key such as `paypal:`, tab indentation, or an unquoted custom URL inside a `[...]` list.

| Where | How |
|---|---|
| Online (paste and check, or generate from usernames) | https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/ |
| npm CLI | `npx fundingcheck` · https://www.npmjs.com/package/fundingcheck |
| Go CLI | `go install github.com/qordjr2037-ctrl/sponsor-4eok-labs/fundingcheck/cmd/fundingcheck@latest` · [fundingcheck/](fundingcheck/) |
| Cheat sheet (all 13 keys, limits, silent mistakes) | https://gist.github.com/qordjr2037-ctrl/98193fb403a7df1371bdf1dd4eb3007c |
| CI (GitHub Actions) | `go run github.com/qordjr2037-ctrl/sponsor-4eok-labs/fundingcheck/cmd/fundingcheck@latest` (exit 1 on problems) |

## Reference page for each key

Accepted format, copy-paste examples and the mistakes that make GitHub hide the link, one page per key:

- [`github`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/github/)
- [`patreon`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/patreon/)
- [`open_collective`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/open_collective/)
- [`ko_fi`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/ko_fi/)
- [`tidelift`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/tidelift/)
- [`community_bridge`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/community_bridge/)
- [`liberapay`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/liberapay/)
- [`issuehunt`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/issuehunt/)
- [`lfx_crowdfunding`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/lfx_crowdfunding/)
- [`polar`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/polar/)
- [`buy_me_a_coffee`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/buy_me_a_coffee/)
- [`thanks_dev`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/thanks_dev/)
- [`custom`](https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/custom/)

Or paste your file into the online checker: https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/funding-yml/

## Other free tools by 4eok Labs

List with links: https://qordjr2037-ctrl.github.io/sponsor-4eok-labs/

## Sponsor

These tools are free. If one saved you time, optional sponsorship keeps them maintained:

- One-time (pay what you want): https://buy.polar.sh/polar_cl_sHPIAUF5R5MIqMypZmJwQc00aKZdHk4aOCTpa02HbWm
- Monthly (USD 3): https://buy.polar.sh/polar_cl_8TdlecxqVBSYt0Y8XQAPVZ4oyYoDKxMzmCHLc2wepeS
