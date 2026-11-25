package main

import (
	"sync"
	"testing"
)

// Each render copies a Catalog out of the map, with a Once that has never
// run, so every render calls the translation service.
func TestEveryRenderLoads(t *testing.T) {
	before := translationService.Calls()
	for range 10 {
		if got := render("fr", "basket"); got != "Panier" {
			t.Fatalf("render(fr, basket) = %q, want Panier", got)
		}
	}
	if n := translationService.Calls() - before; n != 10 {
		t.Errorf("10 renders called the translation service %d times, want 10", n)
	}
}

// Every goroutine works on its own copy, so nothing is shared and the race
// detector has nothing to report.
func TestConcurrentRendersDontRace(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			want := map[int]string{0: "Basket", 1: "Warenkorb", 2: "Panier", 3: "Basket"}[i%4]
			if got := render([]string{"en", "de", "fr", "es"}[i%4], "basket"); got != want {
				t.Errorf("render = %q, want %q", got, want)
			}
		})
	}
	wg.Wait()
}

// The fix: keep pointers in the map, so every render uses the one Catalog
// (and its Once) per language.
func TestPointersLoadOncePerLanguage(t *testing.T) {
	shared := map[string]*Catalog{
		"en": {lang: "en"},
		"de": {lang: "de"},
		"fr": {lang: "fr"},
	}
	renderShared := func(lang, key string) string {
		cat, ok := shared[lang]
		if !ok {
			cat = shared["en"]
		}
		return cat.Text(key)
	}
	before := translationService.Calls()
	var wg sync.WaitGroup
	for i := range 200 {
		wg.Go(func() {
			lang := []string{"en", "de", "fr", "es"}[i%4]
			renderShared(lang, "basket")
			renderShared(lang, "checkout")
		})
	}
	wg.Wait()
	if got := renderShared("de", "basket") + " " + renderShared("es", "checkout"); got != "Warenkorb Checkout" {
		t.Errorf("renders = %q, want Warenkorb Checkout", got)
	}
	if n := translationService.Calls() - before; n != 3 {
		t.Errorf("translation service called %d times, want 3 (once per catalog)", n)
	}
}
