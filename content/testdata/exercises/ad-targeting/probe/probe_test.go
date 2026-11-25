package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The second Load's plain writes race with the ad servers' reads.
func TestRunRaces(t *testing.T) {
	t.Log(run())
}

// The first Load alone is race-free: the fields are written before the
// Store, and a reader only reads them after a Load that sees true.
func TestFirstLoadIsSafe(t *testing.T) {
	tg := &Targeting{}
	var wg sync.WaitGroup
	wg.Go(func() { tg.Load(1, map[string]string{"sports": "running shoes"}) })
	for range 4 {
		wg.Go(func() {
			for {
				if ad, v := tg.AdFor("sports"); v == 1 {
					if ad != "running shoes" {
						t.Errorf("AdFor = %q, %d", ad, v)
					}
					return
				}
			}
		})
	}
	wg.Wait()
}

// The colleague's fix: clear the flag, write, set it again. A reader that
// saw true before the flag was cleared still reads while the fields are
// written, so it still races.
type flagDance struct {
	loaded atomic.Bool
	ads    map[string]string
}

func (f *flagDance) Load(ads map[string]string) {
	f.loaded.Store(false)
	f.ads = ads
	f.loaded.Store(true)
}

func (f *flagDance) AdFor(segment string) string {
	if !f.loaded.Load() {
		return "house ad"
	}
	return f.ads[segment]
}

func TestFlagDanceStillRaces(t *testing.T) {
	f := &flagDance{}
	f.Load(map[string]string{"sports": "running shoes"})
	var wg sync.WaitGroup
	for range 4 { // ad servers, serving from the first rules
		wg.Go(func() {
			for range 300 {
				f.AdFor("sports")
				time.Sleep(20 * time.Microsecond)
			}
		})
	}
	time.Sleep(2 * time.Millisecond)
	f.Load(map[string]string{"sports": "football boots"})
	wg.Wait()
}

// The fix: one atomic pointer to rules that are never changed once stored.
type rules struct {
	version int
	ads     map[string]string
}

func TestPointerIsRaceFree(t *testing.T) {
	var cur atomic.Pointer[rules]
	var wg sync.WaitGroup
	wg.Go(func() {
		cur.Store(&rules{1, map[string]string{"sports": "running shoes"}})
		cur.Store(&rules{2, map[string]string{"sports": "football boots"}})
	})
	for range 4 {
		wg.Go(func() {
			for range 1000 {
				if r := cur.Load(); r != nil {
					want := map[int]string{1: "running shoes", 2: "football boots"}[r.version]
					if r.ads["sports"] != want {
						t.Errorf("rules v%d show %q", r.version, r.ads["sports"])
					}
				}
			}
		})
	}
	wg.Wait()
}
