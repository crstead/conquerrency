package main

import (
	"testing"
	"testing/synctest"
)

func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
