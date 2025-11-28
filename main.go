package main

import (
	"log"
	"net/http"

	"backend_golang/routes"
)

func main() {
	r := routes.InitRoutes()
	log.Println("Server running on :8090")
	log.Fatal(http.ListenAndServe(":8090", r))
}
