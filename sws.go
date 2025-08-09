// build a web server that simply servers files from the running directory
package main

import (
	"fmt"
	"net/http"
	"os"
)

// log each file servered to stdout
func fileServerWithLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Serving file:", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	// Get the current working directory
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error getting current directory:", err)
		return
	}

	// Serve files from the current directory
	http.Handle("/", http.FileServer(http.Dir(dir)))
	fmt.Println("Serving files from:", dir)
	err = http.ListenAndServe(":8080", fileServerWithLogging(http.DefaultServeMux))
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
// To run this server, save the code in a file named sws.go and run it using:
// go run sws.go