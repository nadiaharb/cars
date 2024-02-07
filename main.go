package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	// "strings"
	// "unicode"
	// "html"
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
	Engine       string `json:"engine"`
	Horsepower   int    `json:"horsepower"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
}
type Manufacturer struct {
	ID           int    `json:"id"`
	Manufacturer string `json:"name"`
	Country      string `json:"country"`
	Founded      int    `json:"foundingYear"`
}
type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type Data struct {
	Model        Model
	Manufacturer Manufacturer
	Category     Category
	InList       bool
	Message      string
}

// Total number of cars
var listlength int

// Terminal switch
var terminal bool = false

// Filter
// User selected categories
var filcats = []int{1, 2, 3, 4}

// User selected horsepower range
var filhpfrom int = 300
var filhpto int = 0

// list of cars to be compared
var compareList []int

// api urls
var modelsApi = "http://localhost:3000/api/models/"
var catsApi = "http://localhost:3000/api/categories/"
var manuactsApi = "http://localhost:3000/api/manufacturers/"

func main() {

	// Get total number of cars
	listlength = getListLength()

	//home page
	http.HandleFunc("/", indexHandler)
	//filters
	http.HandleFunc("/filter", filterHandler)
	// Handle requests to the car/id  endpoint
	http.HandleFunc("/car/", func(w http.ResponseWriter, r *http.Request) {

		id, _ := strconv.Atoi(GetId(r.URL.Path))

		model, man, cat := getCarData(id)
		car := Data{
			Model:        model,
			Manufacturer: man,
			Category:     cat,
		}
		carHandler(w, r, car)
	})
	//Handle compare
	http.HandleFunc("/compare", func(w http.ResponseWriter, r *http.Request) {
		var cars []Data
		for _, carId := range compareList {
			cars = append(cars, getCompareCar(carId))
		}

		comparePageHandler(w, r, cars)
	})
	Server()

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
