package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
)

func main() {
	http.HandleFunc("/temp", func(w http.ResponseWriter, r *http.Request) {
		temp := 20.0 + rand.Float64()*10.0
		data := map[string]interface{}{
			"current": map[string]float64{
				"temp": temp,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
		fmt.Printf("Served mock temp: %.2f\n", temp)
	})

	fmt.Println("Mock server running on :8080")
	http.ListenAndServe(":8080", nil)
}
