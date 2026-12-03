package core

import "testing"

func TestConvert(t *testing.T) {
	cases := map[string]string{
		"uvfdm":   "عربية",
		"ثىلمهسا": "english",
		"hgsghl":  "السلام",
		"Hhmd":    "أاةي",
	}
	for in, want := range cases {
		if got := Convert(in); got != want {
			t.Errorf("Convert(%q)=%q want %q", in, got, want)
		}
	}
}
