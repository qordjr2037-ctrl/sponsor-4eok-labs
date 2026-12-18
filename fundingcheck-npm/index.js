'use strict';

const reUser = /^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$/;
const reGHUser = /^[A-Za-z0-9](?:[A-Za-z0-9]|-[A-Za-z0-9]){0,38}$/;
const reTidelift = /^(npm|pypi|rubygems|maven|packagist|nuget)\/[^\s/][^\s]*$/;
const reThanks = /^u\/(gh|gl)\/[A-Za-z0-9._-]+$/;
const reURL = /^https?:\/\/[^\s]+$/;

const PLATFORMS = {
  github: { max: 4, url: 'https://github.com/sponsors/%s', check: reGHUser },
  patreon: { max: 1, url: 'https://www.patreon.com/%s', check: reUser },
  open_collective: { max: 1, url: 'https://opencollective.com/%s', check: reUser },
  ko_fi: { max: 1, url: 'https://ko-fi.com/%s', check: reUser },
  tidelift: { max: 1, url: 'https://tidelift.com/funding/github/%s', check: reTidelift },
  community_bridge: { max: 1, url: 'https://crowdfunding.lfx.linuxfoundation.org/projects/%s', check: reUser },
  liberapay: { max: 1, url: 'https://liberapay.com/%s', check: reUser },
  issuehunt: { max: 1, url: 'https://issuehunt.io/r/%s', check: reUser },
  lfx_crowdfunding: { max: 1, url: 'https://crowdfunding.lfx.linuxfoundation.org/projects/%s', check: reUser },
  polar: { max: 1, url: 'https://polar.sh/%s', check: reUser },
  buy_me_a_coffee: { max: 1, url: 'https://buymeacoffee.com/%s', check: reUser },
  thanks_dev: { max: 1, url: 'https://thanks.dev/%s', check: reThanks },
  custom: { max: 4, url: '%s', check: reURL },
};

const keys = () => Object.keys(PLATFORMS).sort();
const isQuoted = (s) => s.length >= 2 && ((s[0] === '"' && s[s.length - 1] === '"') || (s[0] === "'" && s[s.length - 1] === "'"));
const unquote = (s) => (isQuoted(s) ? s.slice(1, -1) : s);

function stripComment(s) {
  let inS = false;
  let inD = false;
  for (let i = 0; i < s.length; i++) {
    const c = s[i];
    if (c === "'" && !inD) inS = !inS;
    else if (c === '"' && !inS) inD = !inD;
    else if (c === '#' && !inS && !inD && (i === 0 || s[i - 1] === ' ' || s[i - 1] === '\t')) return s.slice(0, i);
  }
  return s;
}

function splitFlow(s) {
  const out = [];
  let b = '';
  let inS = false;
  let inD = false;
  for (const c of s) {
    if (c === "'" && !inD) { inS = !inS; b += c; }
    else if (c === '"' && !inS) { inD = !inD; b += c; }
    else if (c === ',' && !inS && !inD) { out.push(unquote(b.trim())); b = ''; }
    else b += c;
  }
  if (b.trim() !== '') out.push(unquote(b.trim()));
  return out;
}

function add(res, key, vals, line) {
  const p = PLATFORMS[key];
  const clean = vals.filter((v) => v !== '');
  if (clean.length === 0) return;
  if (clean.length > p.max) res.problems.push({ line, key, message: clean.length + ' values, GitHub accepts at most ' + p.max, error: true });
  for (const v of clean) {
    if (!p.check.test(v)) {
      let msg = 'invalid value "' + v + '"';
      if (key === 'custom') msg += '; use a full http:// or https:// URL';
      else if (v.includes('://')) msg += '; use the username, not a URL';
      res.problems.push({ line, key, message: msg, error: true });
      continue;
    }
    res.links.push({ key, value: v, url: key === 'custom' ? v : p.url.replace('%s', v), line });
  }
}

function check(src) {
  const res = { links: [], problems: [] };
  const seen = {};
  let listKey = '';
  let listLine = 0;
  let listVals = [];
  const flush = () => {
    if (listKey) { add(res, listKey, listVals, listLine); listKey = ''; listVals = []; }
  };
  const lines = String(src).split(/\n/);
  for (let idx = 0; idx < lines.length; idx++) {
    const n = idx + 1;
    const raw = lines[idx].replace(/[ \t\r]+$/, '');
    const line = stripComment(raw);
    if (line.trim() === '') continue;
    if (raw.startsWith('\t')) {
      res.problems.push({ line: n, key: 'yaml', message: 'tab indentation is not valid YAML', error: true });
      continue;
    }
    const t = line.trim();
    if (t.startsWith('- ') || t === '-') {
      if (!listKey) {
        res.problems.push({ line: n, key: 'yaml', message: 'list item without a key', error: true });
        continue;
      }
      listVals.push(unquote(t.slice(1).trim()));
      continue;
    }
    flush();
    const i = t.indexOf(':');
    if (i <= 0) {
      res.problems.push({ line: n, key: 'yaml', message: 'expected key: value', error: true });
      continue;
    }
    const key = t.slice(0, i).trim();
    const val = t.slice(i + 1).trim();
    if (seen[key]) res.problems.push({ line: n, key, message: 'duplicate key (first on line ' + seen[key] + '); GitHub keeps only one', error: true });
    seen[key] = n;
    if (!PLATFORMS[key]) {
      res.problems.push({ line: n, key, message: 'unknown platform key; supported: ' + keys().join(', '), error: true });
      continue;
    }
    if (['', '~', 'null', "''", '""'].includes(val)) {
      listKey = key;
      listLine = n;
    } else if (val.startsWith('[')) {
      if (!val.endsWith(']')) {
        res.problems.push({ line: n, key, message: 'unterminated [ list', error: true });
        continue;
      }
      add(res, key, splitFlow(val.slice(1, -1)), n);
    } else {
      if (key === 'custom' && val.includes('://') && !isQuoted(val)) {
        res.problems.push({ line: n, key, message: 'quote URLs that contain \':\' ("https://...") so YAML keeps them as one string', error: false });
      }
      add(res, key, [unquote(val)], n);
    }
  }
  flush();
  if (res.links.length === 0) res.problems.push({ line: 0, key: 'file', message: 'no funding links; GitHub will not show a Sponsor button', error: true });
  res.ok = !res.problems.some((p) => p.error);
  return res;
}

function format(p) {
  const lvl = p.error ? 'error' : 'warning';
  return p.line > 0 ? 'line ' + p.line + ': ' + lvl + ': ' + p.key + ': ' + p.message : lvl + ': ' + p.key + ': ' + p.message;
}

module.exports = { check, format, keys, PLATFORMS };
