package main

import (
	"fmt"
	"time"
	"sync"
)

var m = sync.Mutex{}
var n = sync.RWMutex{}
var wg = sync.WaitGroup{}
var dbData = []string{"id1", "id2", "id3", "id4", "id5"}
var results = []string{}

func main() {
	t0 := time.Now()

	for i := 0; i<len(dbData); i++ {
		// We were calling the database sequentially, so the total execution time will be the sum of all the delays
		// dbCall(i) 
		// Use a go keyword to call the database concurrently, so the total execution time will be the maximum delay among all the calls
		wg.Add(1)
		go dbCall(i) 
	}
	wg.Wait()
	fmt.Printf("\nTotal Execution time: %v", time.Since(t0))
	fmt.Printf("\nResults: %v", results)
	log()

}

func dbCall(i int) {
	var delay float32 = 2000
	time.Sleep(time.Duration(delay) * time.Millisecond)
	fmt.Printf("The result from the database is %v and the delay was %v milliseconds\n", dbData[i], delay)
	m.Lock()
	results = append(results, dbData[i])
	m.Unlock()
	wg.Done()
}

func log() {
	n.RLock()
	fmt.Printf("\nThe results are %v\n", results)
	n.RUnlock()
}

// ReadLocks vs Locks
// ReadLocks allow multiple goroutines to read from the shared resource concurrently, while Locks allow only one goroutine to access the shared resource at a time. 
// ReadLocks are used when you want to allow multiple readers but no writers, while Locks are used when you want to allow only one writer and no readers. 
// In this example, we use a Lock to protect the results slice when we append new data to it, and we use a ReadLock to read the results slice when we log the results.