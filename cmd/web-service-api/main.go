// Based on A.54. Web Service API Server lesson
// from Dasar Pemrograman Golang book by Noval Agung

package main

import (
	"fmt"
	"encoding/json"
	"net/http"
)


func main() {
	http.HandleFunc("/users", users)
	http.HandleFunc("/user", user)

	fmt.Println("Menjalankan server di http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}



// entitas/schema
type student struct{
	ID    string
	Name  string
	Grade int
}

// table
var data = []student{
	{"001", "Agus", 11},
	{"002", "Farhan", 15},
	{"003", "Siti", 13},
}

func users(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "GET" {
		result, err := json.Marshal(data)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Write(result)
		return
	}

	http.Error(w, "", http.StatusBadRequest)
}

func user(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "POST" {
		id := r.FormValue("id")
		var result []byte
		var err error

		for _, datum := range data {
			if datum.ID == id {
				result, err = json.Marshal(datum)

				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				w.Write(result)
				return
			}
		}

		http.Error(w, "Pengguna tidak ditemukan", http.StatusNotFound)
	}

	http.Error(w, "", http.StatusBadRequest)
}
