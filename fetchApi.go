package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func GetModelInfo(url string) Model {
	//get api data
	responseBytes := ApiCall(url)
	// Convert to struct
	var mod Model
	err := json.Unmarshal(responseBytes, &mod)
	Error(err)

	return mod

}

func GetManufacturerInfo(url string) Manufacturer {
	responseBytes := ApiCall(url)

	var man Manufacturer
	err := json.Unmarshal(responseBytes, &man)
	Error(err)

	return man
}

func GetCategoryInfo(url string) Category {
	responseBytes := ApiCall(url)
	var cat Category
	err := json.Unmarshal(responseBytes, &cat)
	Error(err)

	return cat
}

// make api call and get data
func ApiCall(url string) []byte {
	// Read from API
	response, err := http.Get(url)
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)
	return responseBytes
}

// Errorchecker
func Error(err error) {
	if err != nil {
		fmt.Println(err)
		fmt.Print(err.Error())
		log.Fatal(err)
		os.Exit(1)
		panic(err)
	}
}

// Extract the ID from the URL
func GetId(urlPath string) string {

	parts := strings.Split(urlPath, "/")
	if len(parts) < 3 || parts[2] == "" {
		//http.NotFound(w, r)
		Error(errors.New("wrong url"))
		return ""
	}
	id := parts[2]
	return id
}
func FetchModels(url string, ch chan []Model) {
	bodyBuffer := ApiCall(url)
	// Define a slice to hold the CarModel objects
	var carModels []Model

	// Unmarshal the JSON array into a slice of CarModel objects
	err := json.Unmarshal(bodyBuffer, &carModels)
	if err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return
	}

	// Send the data slice through the channel
	ch <- carModels

}

// get all Manufacturers
func FetchManufacts(url string, ch chan []Manufacturer) {

	bodyBuffer := ApiCall(url)

	// Define a slice to hold the CarModel objects
	var Manufacturers []Manufacturer

	// Unmarshal the JSON array into a slice of CarModel objects
	err := json.Unmarshal(bodyBuffer, &Manufacturers)
	if err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return
	}

	// Send the data slice through the channel
	ch <- Manufacturers

}

// get all Categories
func FetchCats(url string, ch chan []Category) {

	bodyBuffer := ApiCall(url)

	// Define a slice to hold the CarModel objects
	var Categories []Category

	// Unmarshal the JSON array into a slice of CarModel objects
	err := json.Unmarshal(bodyBuffer, &Categories)
	if err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return
	}

	// Send the data slice through the channel
	ch <- Categories

}
