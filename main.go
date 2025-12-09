package main

import (
	"fmt"
	"net/http"
)

func Handle(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
}

func Homepage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the Homepage!")
}

func main() {
	http.HandleFunc("/", Handle)
	http.HandleFunc("/home", Homepage)
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)

}
