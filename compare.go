package main

import (
	"fmt"
	"net/http"
)

// /UPLOAD
func CompareCarsList(w http.ResponseWriter, r *http.Request, id int) {

	if len(compareList) < 2 {
		compareList = append(compareList, id)

	} else if len(compareList) == 2 {
		// Set the status code to Bad Request
		//w.WriteHeader(http.StatusBadRequest)

		msg := "You have 2 cars in your list"
		fmt.Println(msg)
		return
	}

	if len(compareList) == 2 {
		http.Redirect(w, r, "/compare", http.StatusSeeOther)

	}

}

// get car info
func getCompareCar(id int) Data {

	model, manufacturer, category := getCarData(id)
	car := Data{
		Model:        model,
		Manufacturer: manufacturer,
		Category:     category,
	}

	return car
}

// check if car in compareList to display correct button
func checkList(compareList []int, id int) bool {
	for _, carId := range compareList {
		if carId == id {
			return true
		}
	}
	return false
}

func RemoveFromCompList(carId int) {
	for i, id := range compareList {
		if carId == id {
			compareList = append(compareList[:i], compareList[i+1:]...)
			break
		}
	}
}
