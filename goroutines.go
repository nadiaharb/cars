package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

// Goroutine fetching model info from API
func getModelInfo(id int, cmod chan Model) {

	num := strconv.Itoa(id)
	responseBytes := fetchApi(modelsApi + num)
	// Read from API

	// Convert to struct
	var mod Model
	err := json.Unmarshal(responseBytes, &mod)
	Error(err)
	// Send to channel
	cmod <- mod
}

// Goroutine fetching manufacturer info from API
func getManufacturerInfo(id int, cman chan Manufacturer) {

	num := strconv.Itoa(id)
	responseBytes := fetchApi(manuactsApi + num)
	// Convert to struct
	var man Manufacturer
	err := json.Unmarshal(responseBytes, &man)
	Error(err)
	// Send to channel
	cman <- man
}

// Goroutine fetching category info from API
func getCategoryInfo(id int, ccat chan Category) {

	num := strconv.Itoa(id)
	responseBytes := fetchApi(catsApi + num)

	// Convert to struct
	var cat Category
	err := json.Unmarshal(responseBytes, &cat)
	Error(err)
	// Send to channel
	ccat <- cat
}

func fetchApi(url string) []byte {
	response, err := http.Get(url)
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)
	return responseBytes

}
