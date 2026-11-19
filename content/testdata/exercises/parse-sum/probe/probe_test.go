package main

import (
	"testing"
	"testing/synctest"
)

func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run([]string{"4", "8", "15", "x", "16"})
	})
}
