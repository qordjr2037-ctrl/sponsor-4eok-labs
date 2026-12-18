'use strict';
const assert = require('assert');
const { check } = require('./index.js');

let r = check('github: [octocat, hubot]\ncustom: ["https://example.com/donate"]\n');
assert.ok(r.ok);
assert.deepStrictEqual(r.links.map((l) => l.url), ['https://github.com/sponsors/octocat', 'https://github.com/sponsors/hubot', 'https://example.com/donate']);

r = check('ko_fi: https://ko-fi.com/me\n');
assert.ok(!r.ok);
assert.match(r.problems[0].message, /username, not a URL/);

r = check('github: [a, b, c, d, e]\n');
assert.ok(r.problems.some((p) => /at most 4/.test(p.message)));

r = check('paypal: me\n');
assert.ok(r.problems.some((p) => /unknown platform key/.test(p.message)));

r = check('github: a\ngithub: b\n');
assert.ok(r.problems.some((p) => /duplicate key/.test(p.message)));

r = check('custom:\n  - "https://a.example/x"\n  - https://b.example/y # note\n');
assert.ok(r.ok);
assert.strictEqual(r.links.length, 2);

r = check('# nothing\n');
assert.ok(r.problems.some((p) => /no funding links/.test(p.message)));

r = check('custom: https://x.example/y\n');
assert.ok(r.ok);
assert.ok(r.problems.some((p) => !p.error));

r = check('thanks_dev: u/gh/octocat\npolar: acme\ntidelift: npm/left-pad\n');
assert.ok(r.ok);
assert.strictEqual(r.links[2].url, 'https://tidelift.com/funding/github/npm/left-pad');
console.log('ok');
