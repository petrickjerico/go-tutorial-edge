package main

import (
	// For formatted I/O
	"fmt"

	// For string conversion and synchronization
	"strconv"

	// For synchronization primitives like Mutex
	"sync"

	// For logging errors
	"log"

	// For handling HTTP requests and responses
	"net/http"
)

var counter int
var mutex = &sync.Mutex{}

func echoString(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hello")
}

func incrementCounter(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	counter++
	fmt.Fprintf(w, "%s", strconv.Itoa(counter))
	mutex.Unlock()
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("./static")))

	http.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hi")
	})
	http.HandleFunc("/echo", echoString)
	http.HandleFunc("/increment", incrementCounter)

	// Uncomment below to serve under HTTP
	// log.Fatal(http.ListenAndServe(":8081", nil))

	// Serve under HTTPS using TLS with the specified certificate and key files
	log.Fatal(http.ListenAndServeTLS(":443", "server.crt", "server.key", nil))

}
