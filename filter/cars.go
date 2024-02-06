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
	
	"html/template"
//	"strings"
//	"unicode"
//	"html"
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
var terminal bool = false
// Filter
// User selected categories
var filcats = []int {1,2,3,4}
// User selected horsepower range
var filhpfrom int = 300
var filhpto int = 0	

func main() {
	
	// Get total number of cars
	listlength = getListLength()
/*	
	// For use in frontend
	// List all categories appearing in cars list
	categories := getListCategories()
	categories = categories	//useless	
	// Get horsepower range
	minhp, maxhp := getRangeHp()
	minhp = minhp	//temporary
	maxhp = maxhp	//to avoid errors
	// Fetch all info for 1 car. Returns 3 structs
	id := 1
	carmod, carman, carcat := getCarData(id)	
	carmod = carmod //for
	carman = carman //no
	carcat = carcat //errors
	
	
	// Filter by category and hp
	var filteredcars []string = getListFiltered(filcats, filhpfrom, filhpto)
	filteredcars = filteredcars //unnecessary line

	// List all cars. Probably not needed, filter outputs full list with 0 input
	var allcars []string = getListAll()
	allcars = allcars //line not needed	
*/	
	
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/filter", filterHandler)
	log.Fatal(http.ListenAndServe(":9000", nil))
		
}

// Template handler filter
var filtertemplate = template.Must(template.New("filtertemplate").ParseFiles("filter.html"))
func filterHandler(w http.ResponseWriter, r *http.Request) {

	// Filter button
	fmt.Print("Filter button was pressed\n")
		
	// Template
	if err := filtertemplate.ExecuteTemplate(w, "filter.html", nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	
	// Get textarea input
	var formhpfrom string = r.FormValue("hpfrom")	
	var formhpto string = r.FormValue("hpto")	
	
	hpfrom, _ := strconv.Atoi(formhpfrom)
	hpto, _ := strconv.Atoi(formhpto)
	var cats = []int{}
	// Filter by category and hp
	var fcars []string = getListFiltered(cats, hpfrom, hpto)
	
	// Display results
	fmt.Fprintf(w, "<br>HP from: ")
	fmt.Fprintf(w, formhpfrom)				
	fmt.Fprintf(w, "<br>HP to: ")
	fmt.Fprintf(w, formhpto)	

	fmt.Fprintf(w, "<br><br>Filtered cars:<br><br>")
	for i := 0; i < len(fcars); i++ {
	fmt.Fprintf(w, string(fcars[i]))
	fmt.Fprintf(w, "<br>")
	}
				
}

// Template handler index
var indextemplate = template.Must(template.New("indextemplate").ParseFiles("index.html"))
func indexHandler(w http.ResponseWriter, r *http.Request) {
		
	err := r.ParseForm()
    if err != nil {
        log.Fatal(err)
    }
	
	if err := indextemplate.ExecuteTemplate(w, "index.html", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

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
// Complete data for 1 car
func getCarData(id int) (Model, Manufacturer, Category) {
	// Channels
	cmod := make(chan Model)
	cman := make(chan Manufacturer)
	ccat := make(chan Category)
	
	// Fetch model info
	go getModelInfo(id, cmod)	
	model := <-cmod
	if terminal {fmt.Print("Model info:\n", model, "\n\n")}
	
	// Fetch manufacturer info
	go getManufacturerInfo(id, cman)	
	manufacturer := <-cman	
				 if terminal {fmt.Print("Manufacturer info:\n", manufacturer, "\n\n")}
	
	// Fetch category info
	go getCategoryInfo(id, ccat)	
	category := <-ccat	
				 if terminal {fmt.Print("Category info:\n", category, "\n\n")}
	
	return model, manufacturer, category	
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
// Filter by category and horsepower
func getListFiltered(filcats []int, filhpfrom int, filhpto int) []string {
	var filcars []string
	var filcatsum int
	cmod := make(chan Model)
	// In case no categories are selected
	for i := 0; i < len(filcats); i++ {
		filcatsum += filcats[i]
	}
	if terminal {fmt.Println("List of filtered cars:")}
	for i := 1; i < listlength + 1; i++ {
		go getModelInfo(i, cmod)
		model := <-cmod
		if (slices.Contains(filcats, model.CategoryID) || filcatsum == 0) && (model.Specifications.Horsepower >= filhpfrom || filhpfrom == 0) && (model.Specifications.Horsepower <= filhpto || filhpto == 0) {
		filcars = append(filcars, model.Name)
		if terminal {fmt.Print("Car ", i, ": ", model.Name, "\n")}
		}
	}
	if terminal {fmt.Println()}
	return filcars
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