package main

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

func hello(w http.ResponseWriter, req *http.Request) {

	fmt.Fprintf(w, "hello\n")
}

func headers(w http.ResponseWriter, req *http.Request) {

	for name, headers := range req.Header {
		for _, h := range headers {
			fmt.Fprintf(w, "%v: %v\n", name, h)
		}
	}
}

func random(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "UUID: %s\n", uuid.New())
}

func main() {

	http.HandleFunc("/hello", hello)
	http.HandleFunc("/headers", headers)
	http.HandleFunc("/random", random)
	http.ListenAndServe(":8080", nil)
}
