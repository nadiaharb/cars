package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func carHandler(w http.ResponseWriter, r *http.Request, car Data) {

	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/base.html", "templates/car.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}

	// Execute the template with the provided data slice
	err = tmpl.Execute(w, car)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error executing template:", err)
		return
	}

}

// Template handler filter
func filterHandler(w http.ResponseWriter, r *http.Request) {
	
////////// Filter //////////
	
	
	var fcars []Model
	
	if r.FormValue("submit") == "filter" {
		
	type Myform struct {
	Cats []string `form:"categories[]"`
	}

	var myform Myform
	r.Bind(&myform)

	fmt.Println(myform.Tags)
		
	// Get textarea input
//		fmt.Println(r.FormValue("categories"))
	formhpfrom := r.FormValue("hpfrom")
	formhpto := r.FormValue("hpto")

	hpfrom, err := strconv.Atoi(formhpfrom)
	if err != nil {
		http.Error(w, "Invalid HP from value", http.StatusBadRequest)
		return
	}

	hpto, err := strconv.Atoi(formhpto)
	if err != nil {
		http.Error(w, "Invalid HP to value", http.StatusBadRequest)
		return
	}
		
	// Cats will be input from category selection
	var cats = []int{}
		
	// Filter by category and hp
	fcars = getListFiltered(cats, hpfrom, hpto)
		if terminal { fmt.Println("Filtered cars: ", fcars) }
	}
	
////////// Search //////////
	
	if r.FormValue("submit") == "find" {
		// Get searchbar input
		find := r.FormValue("find")
		fmt.Print("Keyword: ", find, "\n\n")
		
		if strings.Contains(find, " ") {
		http.Error(w, "Search box needs to have one keyword", http.StatusBadRequest)
		return
		}
		fcars = getListFind(find)
	}
	

	// Template	
	tmpl, err := template.ParseFiles("templates/base.html", "templates/filter.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}
	
	
	
	// Execute the template with the provided data slice
	err = tmpl.Execute(w, fcars)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error executing template:", err)
		return
	}

}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	cars := getListAll()
	err := r.ParseForm()
	if err != nil {
		log.Fatal(err)
	}
	// Template handler index
	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/base.html", "templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}

	// Execute the template with the provided data slice
	err = tmpl.Execute(w, cars)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error executing template:", err)
		return
	}

}
