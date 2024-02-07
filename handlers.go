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
		
	var fcars []Model
	
	if r.FormValue("submit") == "filter" || r.FormValue("submit") == "find" {		
		// Get selected categories
		var cats []string = r.Form["categories"]
		var cati []int
		for i := 0; i < len(cats); i++ {
			c, _ := strconv.Atoi(cats[i])
			cati = append(cati, c)
		}		
		// Get textarea input
		var hpfrom int
		var hpto int
		var err error
		formhpfrom := r.FormValue("hpfrom")
		formhpto := r.FormValue("hpto")
		// Atoi, accept empty values
		if formhpfrom == "0" || formhpfrom == "" { hpfrom = 0 
		} else { 
			hpfrom, err = strconv.Atoi(formhpfrom)
			if err != nil {
				http.Error(w, "Invalid HP from value", http.StatusBadRequest)
				return }
		}		
		if formhpto == "0" || formhpto == "" { hpto = 0 			
		} else { 
			hpto, err = strconv.Atoi(formhpto)
			if err != nil {
				http.Error(w, "Invalid HP to value", http.StatusBadRequest)
				return
			} 
		}
		
		// Get searchbox input
		find := r.FormValue("find")
		if terminal { fmt.Print("Keyword: ", find, "\n\n") }
		
		if strings.Contains(find, " ") {
			http.Error(w, "Search box needs to have one keyword", http.StatusBadRequest)
			return
		}
		
		// Filter by category, hp and keyword
		fcars = getListFiltered(cati, hpfrom, hpto, find)
			if terminal { fmt.Println("Filtered cars: ", fcars) }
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
