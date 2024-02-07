package main

import (
	"net/http"
)

// /UPLOAD
func CompareCarsList(w http.ResponseWriter, r *http.Request, id int) {

	if len(compareList) < 2 {
		compareList = append(compareList, id)

	} else if len(compareList) > 1 {
		compareList[1] = id
	}
	http.Redirect(w, r, "/compare", http.StatusSeeOther)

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
