package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

// Goroutine fetching model info
func getModelInfo(id int, cmod chan Model) {

	num := strconv.Itoa(id)
	// Read from API
	capi := make(chan []byte)
	go fetchApi(modelsApi + num, capi)
	responseBytes := <-capi	
	// Convert to struct
	var mod Model
	err := json.Unmarshal(responseBytes, &mod)
	Error(err)	
	// Send to channel
	cmod <- mod
}

// Goroutine fetching manufacturer info
func getManufacturerInfo(id int, cman chan Manufacturer) {

	num := strconv.Itoa(id)
	// Read from API
	capi := make(chan []byte)
	go fetchApi(manuactsApi + num, capi)
	responseBytes := <-capi
	// Convert to struct
	var man Manufacturer
	err := json.Unmarshal(responseBytes, &man)
	Error(err)
	// Send to channel
	cman <- man
}

// Goroutine fetching category info
func getCategoryInfo(id int, ccat chan Category) {

	num := strconv.Itoa(id)
	// Read from API
	capi := make(chan []byte)
	go fetchApi(catsApi + num, capi)
	responseBytes := <-capi
	// Convert to struct
	var cat Category
	err := json.Unmarshal(responseBytes, &cat)
	Error(err)
	// Send to channel
	ccat <- cat
}

// Goroutine reading from API
func fetchApi(url string, capi chan []byte) {
	response, err := http.Get(url)
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)
	capi <- responseBytes
}
