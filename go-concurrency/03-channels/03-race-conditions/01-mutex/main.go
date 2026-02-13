package main

import (
	"fmt"
	"sync"
)

type database struct {
	// users store, simulated by map
	// maps are not thread safe in go
	users        map[int]string
	sync.RWMutex //important: mutex lock
}

func (db *database) addUser(id int) {
	db.Lock()
	defer db.Unlock()
	db.users[id] = fmt.Sprintf("user-%d", id)
}

// error: fatal error: concurrent map writes
// tip: we can check for race conditions using the following command:
// go run -race main.go
// we can solve this concurrent write race condition using mutex
func main() {
	db := database{
		users: make(map[int]string),
	}

	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			db.addUser(i)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			db.addUser(i)
		}
	}()

	wg.Wait()
	fmt.Println("Done. Users:")
	fmt.Println(db.users)
}
