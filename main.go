package main

import "log"

func main() {
	store, err := NewPostgrestStore()
	if err != nil {
		log.Fatal(err)
	}
	if err := store.Init(); err != nil {
		log.Fatal(err)
	}
	server := newApiServer(":3000", store)
	server.Run()
}
