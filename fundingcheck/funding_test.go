package fundingcheck

import "testing"

func TestValid(t *testing.T) {
	r := Check("github: [octocat, surftocat]\npatreon: octocat\ntidelift: npm/octo-package\ncustom: [\"https://www.paypal.me/octocat\", \"https://octocat.com\"]\n")
	if !r.OK() {
		t.Fatalf("unexpected problems: %v", r.Problems)
	}
	if len(r.Links) != 6 {
		t.Fatalf("want 6 links, got %d", len(r.Links))
	}
	if r.Links[0].URL != "https://github.com/sponsors/octocat" {
		t.Fatalf("bad url %s", r.Links[0].URL)
	}
}

func TestBlockList(t *testing.T) {
	r := Check("custom:\n  - \"https://a.example\"\n  - https://b.example # note\n")
	if !r.OK() || len(r.Links) != 2 {
		t.Fatalf("got %v %v", r.Links, r.Problems)
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]string{
		"unknown":    "paypal: me\n",
		"too many":   "github: [a, b, c, d, e]\n",
		"url user":   "ko_fi: https://ko-fi.com/me\n",
		"bad tide":   "tidelift: cargo/x\n",
		"bad custom": "custom: www.example.com\n",
		"empty":      "# nothing\n",
		"duplicate":  "github: a\ngithub: b\n",
	}
	for name, src := range cases {
		if Check(src).OK() {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestPolarThanks(t *testing.T) {
	r := Check("polar: 4eok-labs\nthanks_dev: u/gh/octocat\nbuy_me_a_coffee: octo\n")
	if !r.OK() || len(r.Links) != 3 {
		t.Fatalf("got %v %v", r.Links, r.Problems)
	}
}
