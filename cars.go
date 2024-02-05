package main

import (
    "fmt"
    "io/ioutil"
    "log"
    "net/http"
    "os"
//	"encoding/json"
)

func main() {
	
	// Read from API
	url := "http://localhost:3000/api/manufacturers"	
	response, err := http.Get(url)
	Error(err)
	
    // Convert *http.Response to []byte
    responseData, err := ioutil.ReadAll(response.Body)
	Error(err)
	
	fmt.Println(string(responseData))
}

// Errorchecker
func Error(err error) {
	if err != nil {
        fmt.Print(err.Error())
		log.Fatal(err)
        os.Exit(1)
		panic(err)
    }
}