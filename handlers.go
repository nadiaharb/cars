package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type IndexData struct {
	Cars []Model
	Last []Model
}

var lastcar int

func carHandler(w http.ResponseWriter, r *http.Request, car Data) {
	if r.Method == http.MethodPost {
		// Get the ID value from the form
		id := r.FormValue("id")
		action := r.Form.Get("action")
		idNum, _ := strconv.Atoi(id)

		if action == "Compare" {
			// Handle the event when the button is clicked with the ID

			//add to list
			CompareCarsList(w, r, idNum)
		} else if action == "Remove" {
			RemoveFromList(idNum)
		} else if action == "AddWish" {
			AddToWishList(w, r, idNum)
		} else if action == "RemoveWish" {
			RemoveFromWishList(idNum)
		}

	}
	//check if car in compare List so correct button (Compare or Remove ) can be displayed
	if checkList(compareList, car.Model.ID) {
		car.InList = true
	}
	if checkList(wishList, car.Model.ID) {
		car.InWish = true
	}
	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/base.html", "templates/car.html")
	if err != nil {
		http.Error(w, "HTTP status: Internal Server Error\n\n\nOh no, the server has crashed!\n\nHang on while we fix the problem and try again in a little while", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}

	// Execute the template with the provided data slice
	err = tmpl.Execute(w, car)
	if err != nil {
		http.Error(w, "HTTP status: Internal Server Error\n\n\nOh no, the server has crashed!\n\nHang on while we fix the problem and try again in a little while", http.StatusInternalServerError)
		fmt.Println("Error executing template:", err)
		return
	}

}

// Template handler filter
func filterHandler(w http.ResponseWriter, r *http.Request) {

	var cati []int
	var find string
	var hpto int
	var hpfrom int
	var fcars []Model

	if r.FormValue("submit") == "filter" || r.FormValue("submit") == "find" {

		// Get selected categories
		var cats []string = r.Form["categories"]
		for i := 0; i < len(cats); i++ {
			c, _ := strconv.Atoi(cats[i])
			cati = append(cati, c)
		}
		// Get textarea input
		var err error
		formhpfrom := r.FormValue("hpfrom")
		formhpto := r.FormValue("hpto")
		// Atoi, accept empty values
		if formhpfrom == "0" || formhpfrom == "" {
			hpfrom = 0
		} else {
			hpfrom, err = strconv.Atoi(formhpfrom)
			if err != nil {
				http.Error(w, "\n\n\nInvalid 'HP from' value! \n\nValue must be a number", http.StatusBadRequest)
				return
			}
		}
		if formhpto == "0" || formhpto == "" {
			hpto = 0
		} else {
			hpto, err = strconv.Atoi(formhpto)
			if err != nil {
				http.Error(w, "\n\n\nInvalid 'HP to' value! \n\nValue must be a number", http.StatusBadRequest)
				return
			}
		}
		// Get searchbox input
		find = r.FormValue("find")
		if terminal {
			fmt.Print("Keyword: ", find, "\n\n")
		}

		if strings.Contains(find, " ") {
			http.Error(w, "\n\n\nInvalid keyword!\n\nSearch box needs to have one keyword or be left empty", http.StatusBadRequest)
			return
		}
		lastcategories = cati
		lasthpmin = hpfrom
		lasthpmax = hpto
		lastsearch = find
	} else {
		// Back to results
		cati = lastcategories
		hpfrom = lasthpmin
		hpto = lasthpmax
		find = lastsearch
	}

	// Filter by category, hp and keyword
	fcars = getListFiltered(cati, hpfrom, hpto, find)
	if terminal {
		fmt.Println("Filtered cars: ", fcars)
	}
	data := IndexData{
		Cars: fcars,
		Last: getLastCar(),
	}
	// Template
	tmpl, err := template.ParseFiles("templates/base.html", "templates/index.html")

	if err != nil {
		http.Error(w, "HTTP status: Internal Server Error\n\n\nOh no, the server has crashed!\n\nHang on while we fix the problem and try again in a little while", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}

	// Execute the template with the provided data slice
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "HTTP status: Internal Server Error\n\n\nOh no, the server has crashed!\n\nHang on while we fix the problem and try again in a little while", http.StatusInternalServerError)
		fmt.Println("Error executing template:", err)
		return
	}

}

// Template handler index
func indexHandler(w http.ResponseWriter, r *http.Request) {
	cars := getListAll()
	err := r.ParseForm()
	if err != nil {
		log.Fatal(err)
	}

	data := IndexData{
		Cars: cars,
		Last: getLastCar(),
	}
	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/base.html", "templates/index.html")
	if err != nil {
		http.Error(w, "HTTP status: Internal Server Error\n\n\nOh no, the server has crashed!\n\nHang on while we fix the problem and try again in a little while", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}

	// Execute the template with the provided data slice
	err = tmpl.Execute(w, data)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "HTTP status: Internal Server Error\n\n\nOh no, the server has crashed!\n\nHang on while we fix the problem and try again in a little while", http.StatusInternalServerError)
		return
	}

}

// Handle compare page
func comparePageHandler(w http.ResponseWriter, r *http.Request, cars []Data) {
	if r.Method == http.MethodPost {
		// Get the ID value from the form
		id := r.FormValue("id")
		action := r.Form.Get("action")

		if action == "Remove" {
			idNum, _ := strconv.Atoi(id)
			//remove car from cars []
			for i, car := range cars {
				if idNum == car.Model.ID {
					cars = append(cars[:i], cars[i+1:]...)
				}
			}
			//remove car Id from list
			RemoveFromList(idNum)

		} else if action == "Clear" {
			//clear list and cars[]
			compareList = []int{}
			cars = []Data{}

		}
	}

	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/base.html", "templates/compare.html")
	if err != nil {
		http.Error(w, "HTTP status: Internal Server Error\n\n\nOh no, the server has crashed!\n\nHang on while we fix the problem and try again in a little while", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}

	// Execute the template with the provided data slice
	err = tmpl.Execute(w, cars)
	if err != nil {
		http.Error(w, "HTTP status: Internal Server Error\n\n\nOh no, the server has crashed!\n\nHang on while we fix the problem and try again in a little while", http.StatusInternalServerError)
		fmt.Println("Error executing template:", err)
		return
	}
}

//handle wish page

func wishPageHandler(w http.ResponseWriter, r *http.Request, cars []Data) {
	if r.Method == http.MethodPost {
		// Get the ID value from the form
		id := r.FormValue("id")
		action := r.Form.Get("action")

		if action == "RemoveWish" {
			idNum, _ := strconv.Atoi(id)
			//remove car from cars []
			for i, car := range cars {
				if idNum == car.Model.ID {
					cars = append(cars[:i], cars[i+1:]...)
				}
			}
			//remove car Id from list
			RemoveFromWishList(idNum)

		} else if action == "Clear" {
			//clear list and cars[]
			wishList = []int{}
			cars = []Data{}

		}
	}

	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/base.html", "templates/wishlist.html")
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
