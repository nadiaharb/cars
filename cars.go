package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"encoding/json"
	"slices"
)

// Structs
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
	Engine       string  `json:"engine"`
	Horsepower   int     `json:"horsepower"`
	Transmission string  `json:"transmission"`
	Drivetrain   string  `json:"drivetrain"`
}
type Manufacturer struct {
    ID            int     `json:"id"`
    Manufacturer  string  `json:"name"`
    Country       string  `json:"country"`
    Founded	      int     `json:"foundingYear"`
}
type Category struct {
    ID            int     `json:"id"`
    Name          string  `json:"name"`
}
// Total number of cars
var listlength int
// Terminal switch
var terminal bool = true

func main() {
		
	// Change this int for different model
	id := 1
	
	// Channels
	cman := make(chan Manufacturer)
	cmod := make(chan Model)
	ccat := make(chan Category)
	
	// Get number of cars
	listlength = getListLength()

	// List all cars
	var allcars []string = getListAll()
	allcars = allcars //line not needed
				  	
	// List all categories appearing in cars list
	categories := getListCategories()
	categories = categories	//useless
	
	// Get horsepower range
	minhp, maxhp := getRangeHp()
	minhp = minhp	//temporary
	maxhp = maxhp	//to avoid errors
	
	
	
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

// Total number of cars in list
func getListLength() int {
		
	// Read from API
	response, err := http.Get("http://localhost:3000/api/categories/")
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)	
	// Convert to struct
	var cat []Category
	err = json.Unmarshal(responseBytes, &cat)
	Error(err)
	
	if terminal {fmt.Print("Number of cars in list:\n", len(cat), "\n\n")}
	return len(cat)
}
// List of all cars
func getListAll() []string {
	var allcars []string
	cmod := make(chan Model)
	if terminal {fmt.Println("List of all cars:")}	
	for i := 1; i < listlength + 1; i++ {
		go getModelInfo(i, cmod)
		model := <-cmod
		allcars = append(allcars, model.Name)
		if terminal {fmt.Print("Car ", i, ": ", model.Name, "\n")}
	}
	if terminal {fmt.Println()}
	return allcars
}
// All different appearing categories
func getListCategories() []int {
	cmod := make(chan Model)
	var categories []int	// Categories by id
	for i := 1; i < listlength + 1; i++ {
		go getModelInfo(i, cmod)	
		model := <-cmod
		if !slices.Contains(categories, model.CategoryID) { 
			categories = append(categories, model.CategoryID)
    	}		
	}
	
	if terminal {
		// List all categories appearing in cars list with name
		ccat := make(chan Category)
		for i := 0; i < len(categories); i++ {
			go getCategoryInfo(categories[i], ccat)
			category := <-ccat	
			fmt.Print("Category ID: ", categories[i], " name: ", category.Name,  "\n")
		}
	fmt.Println()
	}
	
	return categories
}
// Range of horsepower in list
func getRangeHp() (int, int) {
	var minhp int = 10000
	var maxhp int
	cmod := make(chan Model)
	for i := 1; i < listlength + 1; i++ {
		go getModelInfo(i, cmod)	
		model := <-cmod
		if model.Specifications.Horsepower > maxhp { 
			maxhp = model.Specifications.Horsepower
    	}
		if model.Specifications.Horsepower < minhp { 
			minhp = model.Specifications.Horsepower
    	}		
	}
	if terminal {fmt.Print("Min.horsepower: ", minhp, " Max.horsepower: ", maxhp,  "\n\n")}
	return minhp, maxhp
}
// Goroutine fetching model info from API
func getModelInfo(id int, cmod chan Model) {
	
    num := strconv.Itoa(id) 
	
	// Read from API
	url := "http://localhost:3000/api/models/" + num
	response, err := http.Get(url)
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)
	// Convert to struct
	var mod Model
	err = json.Unmarshal(responseBytes, &mod)
	Error(err)
	// Send to channel
	cmod <- mod
}
// Goroutine fetching manufacturer info from API
func getManufacturerInfo(id int, cman chan Manufacturer) {
	
    num := strconv.Itoa(id) 
	
	// Read from API
	url := "http://localhost:3000/api/manufacturers/" + num
	response, err := http.Get(url)
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)
	// Convert to struct
	var man Manufacturer
	err = json.Unmarshal(responseBytes, &man)
	Error(err)
	// Send to channel	
	cman <- man
}
// Goroutine fetching category info from API
func getCategoryInfo(id int, ccat chan Category) {
	
    num := strconv.Itoa(id) 
	
	// Read from API
	url := "http://localhost:3000/api/categories/" + num
	response, err := http.Get(url)
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)
	// Convert to struct
	var cat Category
	err = json.Unmarshal(responseBytes, &cat)
	Error(err)
	// Send to channel	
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