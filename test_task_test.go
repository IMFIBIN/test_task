package main

import (
	"math/rand"
	"sync"
	"testing"
	"time"
)

/*
412 - год рождения Диогена Синопского, известного своей любовью 
	  маструбировать в бочке на улице
*/

const year = 412

func TestSafeMap(t *testing.T) {

	rand.Seed(time.Now().UnixNano())

	sm := NewSafeMap()

	var wg sync.WaitGroup

	workers := 4

	for i := 0; i < workers; i++ {

		wg.Add(1)

		go func() {
			defer wg.Done()

			keys := rand.Perm(year)

			for _, k := range keys {

				key := k + 1

				sm.mu.Lock()

				sm.accessCount++

				val, ok := sm.data[key]
				if !ok {
					sm.data[key] = 0
					sm.addCount++
					val = 0
				}

				sm.data[key] = val + 1

				sm.mu.Unlock()
			}

		}()
	}

	wg.Wait()

	access, adds := sm.Stats()

	if access != year*workers {
		t.Fatalf("wrong access count: got %d want %d", access, year*workers)
	}

	if adds != year {
		t.Fatalf("wrong add count: got %d want %d", adds, year)
	}

	for i := 1; i <= year; i++ {

		v := sm.Get(i)

		if v != workers {
			t.Fatalf("key %d wrong value: got %d want %d", i, v, workers)
		}
	}
}