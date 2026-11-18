package suggest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// source returns a Source that answers after d with count suggestions.
func source(name string, d time.Duration, count int) Source {
	return func(p string) []string {
		time.Sleep(d)
		var out []string
		for i := range count {
			out = append(out, fmt.Sprintf("%s-%s%d", name, p, i))
		}
		return out
	}
}

func TestSuggestReturnsAsSoonAsItHasN(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		sources := []Source{source("history", 10*time.Millisecond, 3), source("dict", time.Hour, 2)}
		got, err := Suggest(context.Background(), sources, "ap", 2)
		if want := []string{"history-ap0", "history-ap1"}; !slices.Equal(got, want) || err != nil {
			t.Fatalf("Suggest = %q, %v, want %q, nil", got, err, want)
		}
		if elapsed := time.Since(start); elapsed != 10*time.Millisecond {
			t.Errorf("Suggest took %v, want 10ms", elapsed)
		}
		time.Sleep(2 * time.Hour)
		synctest.Wait()
	})
}

func TestSuggestAllWhenSourcesRunOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sources := []Source{source("contacts", time.Second, 6)}
		got, err := Suggest(context.Background(), sources, "jo", 10)
		want := []string{"contacts-jo0", "contacts-jo1", "contacts-jo2", "contacts-jo3", "contacts-jo4", "contacts-jo5"}
		if !slices.Equal(got, want) || err != nil {
			t.Fatalf("Suggest = %q, %v, want %q, nil", got, err, want)
		}
	})
}

func TestSuggestManyPerSourceLeavesNothing(t *testing.T) {
	// Every source has far more suggestions than are wanted.
	synctest.Test(t, func(t *testing.T) {
		var sources []Source
		for i := range 4 {
			sources = append(sources, source(fmt.Sprint("s", i), time.Second, 20))
		}
		got, err := Suggest(context.Background(), sources, "x", 3)
		if len(got) != 3 || err != nil {
			t.Fatalf("Suggest = %q, %v, want 3 suggestions, nil", got, err)
		}
		time.Sleep(time.Hour)
		synctest.Wait()
	})
}

func TestSuggestDeadlineBeforeAnything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		sources := []Source{source("a", time.Hour, 5), source("b", time.Hour, 5)}
		got, err := Suggest(ctx, sources, "q", 3)
		if len(got) != 0 || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Suggest = %q, %v, want none, DeadlineExceeded", got, err)
		}
		if elapsed := time.Since(start); elapsed != time.Second {
			t.Errorf("Suggest gave up after %v, want 1s", elapsed)
		}
		time.Sleep(2 * time.Hour)
		synctest.Wait()
	})
}

func TestManyCallsLeaveNothingRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sources := []Source{
			source("fast", time.Millisecond, 4),
			source("mid", time.Second, 4),
			source("slow", time.Minute, 4),
		}
		for i := range 20 {
			if got, err := Suggest(context.Background(), sources, "k", 2); len(got) != 2 || err != nil {
				t.Fatalf("call %d: Suggest = %q, %v, want 2 suggestions, nil", i, got, err)
			}
		}
		time.Sleep(time.Hour)
		synctest.Wait()
	})
}
