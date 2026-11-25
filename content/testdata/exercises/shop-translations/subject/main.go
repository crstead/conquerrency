package main

import (
	"fmt"
	"sync"
)

// A Catalog holds one language's strings for the shop's web pages. They
// are loaded from the translation service the first time they're needed.
type Catalog struct {
	lang string
	once sync.Once
	strs map[string]string
}

func (c *Catalog) Text(key string) string {
	c.once.Do(func() {
		c.strs = translationService.load(c.lang)
	})
	return c.strs[key]
}

var catalogs = map[string]Catalog{
	"en": {lang: "en"},
	"de": {lang: "de"},
	"fr": {lang: "fr"},
}

// render looks up one string of a page, in English if the language isn't
// supported.
func render(lang, key string) string {
	cat, ok := catalogs[lang]
	if !ok {
		cat = catalogs["en"]
	}
	return cat.Text(key)
}

// service stands in for the translation service, and counts its calls.
type service struct {
	mu    sync.Mutex
	calls int
}

var translationService = &service{}

func (s *service) load(lang string) map[string]string {
	s.mu.Lock()
	s.calls++
	s.mu.Unlock()
	return map[string]map[string]string{
		"en": {"basket": "Basket", "checkout": "Checkout"},
		"de": {"basket": "Warenkorb", "checkout": "Zur Kasse"},
		"fr": {"basket": "Panier", "checkout": "Commander"},
	}[lang]
}

func (s *service) Calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func main() {
	langs := []string{"en", "de", "fr", "es"}
	var wg sync.WaitGroup
	for i := range 200 { // 200 page views, in four languages
		wg.Go(func() {
			render(langs[i%4], "basket")
			render(langs[i%4], "checkout")
		})
	}
	wg.Wait()
	fmt.Println(render("de", "basket"), render("es", "checkout"))
	fmt.Println("translation service calls:", translationService.Calls())
}
