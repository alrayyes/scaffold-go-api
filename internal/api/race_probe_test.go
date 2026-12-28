package api

import (
	"sync"
	"testing"
	"time"
)

// Deliberate data race: scratch reproduction for #186, never merged.
func TestDeliberateRace(t *testing.T) {
	var x int
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		x = 1
		raceProbe()
	}()
	go func() {
		defer wg.Done()
		time.Sleep(100 * time.Millisecond)
		raceProbe()
		x = 2
	}()
	wg.Wait()
	t.Log(x)
}
