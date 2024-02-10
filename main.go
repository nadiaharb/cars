package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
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
	InWish       bool
	Message      string
}

// Total number of cars
var listlength int

// list of cars to be compared
var compareList []int

// list of cars in wish list
var wishList []int

// History

var lastcategories []int
var lasthpmin int
var lasthpmax int
var lastsearch string
var savedcars []int

// Api urls
var modelsApi = "http://localhost:3000/api/models/"
var catsApi = "http://localhost:3000/api/categories/"
var manuactsApi = "http://localhost:3000/api/manufacturers/"

// Terminal switch
var terminal bool = false

func main() {

	// Get total number of cars
	listlength = getListLength()

	// Home page
	http.HandleFunc("/", indexHandler)
	// Filters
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
			cars = append(cars, getListCar(carId))
		}
		comparePageHandler(w, r, cars)
	})
	////Handle wishlist
	http.HandleFunc("/wishlist", func(w http.ResponseWriter, r *http.Request) {
		var cars []Data
		for _, carId := range wishList {
			cars = append(cars, getListCar(carId))
		}

		wishPageHandler(w, r, cars)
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

// Extract ID from URL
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
func getLastCar() []Model {
	var lastViewedSlice []Model
	if lastcar == 0 {
		lastViewedSlice = []Model{}
	} else {
		lastViewedCar, _, _ := getCarData(lastcar)
		lastViewedSlice = append(lastViewedSlice, lastViewedCar)
	}
	return lastViewedSlice
}
