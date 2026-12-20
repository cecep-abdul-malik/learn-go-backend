// Based on A.55. Simple Client HTTP Request lesson
// from Dasar Pemrograman Golang


package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)


func main() {
	users, err := fetchUsers()
	if err != nil {
		fmt.Println("Error!", err.Error())
	}
	
	for _, u := range users {
		fmt.Printf("ID: %s\t Name: %s\t Grade: %d\n", u.ID, u.Name, u.Grade)
	}
}



var baseURL = "http://localhost:8080"

type student struct {
	ID    string
	Name  string
	Grade int
}

func fetchUsers() ([]student, error) {
	var err error
	var client = &http.Client{}
	var data []student

	request, err := http.NewRequest("GET", baseURL+"/users", nil)
	if err != nil {
		// propagates err
		return nil, err
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	err = json.NewDecoder(response.Body).Decode(&data)
	if err != nil {
		return nil, err
	}

	return data, nil
}
