package words

import (
	"slices"
	"testing"
	"testing/synctest"
)

func TestWordsClosesAfterLastWord(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var got []string
		ch := Words("  to be\tor\nnot ")
		for w := range ch {
			got = append(got, w)
		}
		if want := []string{"to", "be", "or", "not"}; !slices.Equal(got, want) {
			t.Fatalf("words received = %q, want %q", got, want)
		}
		if w, ok := <-ch; ok {
			t.Fatalf("received %q after the last word; the channel should be closed", w)
		}
	})
}

func TestWordsEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if w, ok := <-Words(" \t\n"); ok {
			t.Fatalf("received %q from text with no words; the channel should be closed", w)
		}
	})
}

func TestLongestTiesAndEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if got, want := Longest("ab cd ef g"), "ab"; got != want {
			t.Errorf("Longest = %q, want %q", got, want)
		}
		if got := Longest(""); got != "" {
			t.Errorf("Longest(\"\") = %q, want \"\"", got)
		}
	})
}
