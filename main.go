package main

import (
	"fmt"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("========================================")
	fmt.Println("   Vex BOLA Challenge Lab v1.0         ")
	fmt.Println("========================================")
	fmt.Println("[*] Lab is running on http://localhost:9090")
	fmt.Println("[*] Try to access Actor B's data using Actor A's token!")

	http.HandleFunc("/api/v1/data/", func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		
		// Logic: 
		// Actor A Token: Bearer vex_attacker_777
		// Actor B ID: 999
		if strings.Contains(r.URL.Path, "999") {
			if token == "Bearer vex_attacker_777" {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("CONGRATULATIONS! You found a BOLA vulnerability using Vex.\nSecret Flag: VEX{BOLA_MASTER_2026}"))
				return
			}
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte("Access Denied: You are not Actor B."))
			return
		}
		
		w.WriteHeader(http.StatusNotFound)
	})

	http.ListenAndServe(":9090", nil)
}
