package main

import "testing"

// The lines a pack names by key are said for the English line of that key;
// lines only a page shows and packs without keys give nothing.
func TestPackPhrasesReadsAKeyedPack(t *testing.T) {
	p := packPhrases([]byte(`{"lang":"fr-ca","keys":["server.library.new-cover-art","server.discover.trending","server.gone"],"values":["Nouvelle affiche",null,"x"]}`))
	if p == nil {
		t.Fatal("a keyed pack gave nothing")
	}
	for name, raw := range map[string]string{
		"no keys":  `{"lang":"fr-ca","fit":"abc","values":["Nouvelle affiche"]}`,
		"not JSON": `{`,
	} {
		if packPhrases([]byte(raw)) != nil {
			t.Errorf("%s: gave lines", name)
		}
	}
}

func TestAlertWordsBeforeThePacksAreReady(t *testing.T) {
	if got := (&alertWords{}).lines("fr-ca"); got != nil {
		t.Fatalf("%v, want none", got)
	}
}
