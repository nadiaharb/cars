package main

import (
	"fmt"
	"log"
	"net/http"
)

func Server() {
	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Serve static files (images) from the "api/images" directory
	http.Handle("/api/images/", http.StripPrefix("/api/images/", http.FileServer(http.Dir("./api/images"))))
	// Start the HTTP server
	fmt.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}

}
