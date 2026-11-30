package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// nimbus's error for Switzerland comes back at 5ms, before stratus's
// forecast at 60ms, and the first reply is shown, error or not.
func TestFirstReplyIsShownEvenIfItFailed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{
			"Chamonix: -4°C, fresh snow (nimbus)",
			"Zermatt: forecast unavailable: nimbus: no coverage for this country",
		}
		start := time.Now()
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
		if d := time.Since(start); d != 25*time.Millisecond {
			t.Errorf("run() took %v, want 25ms (20ms + 5ms)", d)
		}
	})
}

// forecastFixed is the fix: skip failed replies, and fail only when every
// provider has.
func forecastFixed(ctx context.Context, resort, country string) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type reply struct {
		text string
		err  error
	}
	replies := make(chan reply, len(providers))
	for _, p := range providers {
		go func() {
			text, err := p.forecast(ctx, resort, country)
			replies <- reply{text, err}
		}()
	}
	var errs []error
	for range providers {
		r := <-replies
		if r.err == nil {
			return r.text, nil
		}
		errs = append(errs, r.err)
	}
	return "", errors.Join(errs...)
}

func TestFixShowsTheNextForecast(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		text, err := forecastFixed(context.Background(), "Zermatt", "CH")
		if text != "-4°C, fresh snow (stratus)" || err != nil || time.Since(start) != 60*time.Millisecond {
			t.Errorf("fixed forecast for Zermatt = %q, %v after %v; want stratus's forecast after 60ms", text, err, time.Since(start))
		}
		start = time.Now()
		text, err = forecastFixed(context.Background(), "Chamonix", "FR")
		if text != "-4°C, fresh snow (nimbus)" || err != nil || time.Since(start) != 20*time.Millisecond {
			t.Errorf("fixed forecast for Chamonix = %q, %v after %v; want nimbus's forecast after 20ms", text, err, time.Since(start))
		}
	})
}

func TestFixFailsOnlyWhenAllFail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		saved := providers
		defer func() { providers = saved }()
		errDown := errors.New("down")
		providers = []provider{
			{"nimbus", 20 * time.Millisecond, map[string]error{"AT": errNoCoverage}},
			{"stratus", 60 * time.Millisecond, map[string]error{"AT": errDown}},
		}
		_, err := forecastFixed(context.Background(), "Ischgl", "AT")
		if !errors.Is(err, errNoCoverage) || !errors.Is(err, errDown) {
			t.Errorf("every provider failed: err = %v, want both errors", err)
		}
	})
}

// The buffer has room for every reply, so the providers that lose don't
// get stuck: synctest would fail the test if any goroutine were left.
func TestNothingLeftBehind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run()
		synctest.Wait()
	})
}
