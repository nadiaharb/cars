package main

import (
    "fmt"
    "io"
    "log"
    "net/http"
    "os"
	"strconv"
	"encoding/json"
)

type Model struct {
	ID             int            `json:"id"`
	Name           string         `json:"name"`
	ManufacturerID int            `json:"manufacturerId"`
	CategoryID     int            `json:"categoryId"`
	Year           int            `json:"year"`
	Specifications Specifications `json:"specifications"`
	Image          string         `json:"image"`
}

type Specifications struct {
	Engine       string `json:"engine"`
	Horsepower   int    `json:"horsepower"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
}

type Manufacturer struct {
	ID				int			`json:"id"`
	Manufacturer	string		`json:"name"`
	Country			string		`json:"country"`
	Founded			int			`json:"foundingYear"`
}

type Category		struct {
	ID				int			`json:"id"`
	Name			string		`json:"name"`
}

func main() {
	
	// Change this int for different model
	id := 1
	
	cman := make(chan Manufacturer)
	cmod := make(chan Model)
	ccat := make(chan Category)
	
	// Fetch model info
	go getModelInfo(id, cmod)	
	model := <-cmod
	
	fmt.Print("Model info:\n", model, "\n\n")
	
	// Fetch manufacturer info
	go getManufacturerInfo(id, cman)	
	manufacturer := <-cman
	
	fmt.Print("Manufacturer info:\n", manufacturer, "\n\n")
	
	// Fetch category info
	go getCategoryInfo(id, ccat)	
	category := <-ccat
	
	fmt.Print("Category info:\n", category, "\n\n")
	
}

func getModelInfo(id int, cmod chan Model) {
	
    num := strconv.Itoa(id) 
	
	// Read from API
	url := "http://localhost:3000/api/models/" + num
	response, err := http.Get(url)
	Error(err)
    // Convert *http.Response to []byte
    responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
//	defer response.Body.Close()
	Error(err)
	// Convert to struct
	var mod Model
	err = json.Unmarshal(responseBytes, &mod)
	Error(err)
	
	cmod <- mod
}

func getManufacturerInfo(id int, cman chan Manufacturer) {
	
    num := strconv.Itoa(id) 
	
	// Read from API
	url := "http://localhost:3000/api/manufacturers/" + num
	response, err := http.Get(url)
	Error(err)
    // Convert *http.Response to []byte
    responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
//	defer response.Body.Close()
	Error(err)
	
	var man Manufacturer
	err = json.Unmarshal(responseBytes, &man)
	Error(err)
	
	cman <- man
}

func getCategoryInfo(id int, ccat chan Category) {
	
    num := strconv.Itoa(id) 
	
	// Read from API
	url := "http://localhost:3000/api/categories/" + num
	response, err := http.Get(url)
	Error(err)
    // Convert *http.Response to []byte
    responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
//	defer response.Body.Close()
	Error(err)
	
	var cat Category
	err = json.Unmarshal(responseBytes, &cat)
	Error(err)
	
	ccat <- cat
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