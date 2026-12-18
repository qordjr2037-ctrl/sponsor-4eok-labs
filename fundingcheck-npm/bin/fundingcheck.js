#!/usr/bin/env node
'use strict';
const fs = require('fs');
const path = require('path');
const { check, format } = require('../index.js');

const args = process.argv.slice(2);
if (args.includes('-h') || args.includes('--help')) {
  console.log('usage: fundingcheck [--online] [-q] [--json] [path/to/FUNDING.yml]');
  process.exit(0);
}
const online = args.includes('--online') || args.includes('-online');
const quiet = args.includes('-q');
const asJson = args.includes('--json');
let file = args.find((a) => !a.startsWith('-'));
if (!file) file = ['.github/FUNDING.yml', 'FUNDING.yml', 'docs/FUNDING.yml'].find((p) => fs.existsSync(p));
if (!file) {
  console.error('fundingcheck: no FUNDING.yml found (looked in .github/, ./ and docs/)');
  process.exit(2);
}
let src;
try {
  src = fs.readFileSync(file, 'utf8');
} catch (e) {
  console.error('fundingcheck: ' + e.message);
  process.exit(2);
}
const name = file.split(path.sep).join('/');
const res = check(src);

async function main() {
  let bad = !res.ok;
  const http = [];
  if (online && typeof fetch === 'function') {
    for (const l of res.links) {
      try {
        const r = await fetch(l.url, { redirect: 'follow', signal: AbortSignal.timeout(15000) });
        http.push({ url: l.url, status: r.status });
        if (r.status >= 400) bad = true;
      } catch (e) {
        http.push({ url: l.url, error: String(e.message || e) });
        bad = true;
      }
    }
  }
  if (asJson) {
    console.log(JSON.stringify({ file: name, ok: !bad, links: res.links, problems: res.problems, http }, null, 2));
  } else {
    if (!quiet) for (const l of res.links) console.log(name + ':' + l.line + '\t' + l.key + '\t' + l.url);
    for (const p of res.problems) console.log(name + ': ' + format(p));
    for (const h of http) {
      if (h.error) console.log(name + ': unreachable: ' + h.url + ': ' + h.error);
      else if (h.status >= 400) console.log(name + ': HTTP ' + h.status + ': ' + h.url);
    }
  }
  process.exit(bad ? 1 : 0);
}
main();
