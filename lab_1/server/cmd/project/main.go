package main

import (
	"invent-web-app/internal/api"
	"log"
)

func main() {
	log.Println("Applicaton start!")
	api.StartServer()
	log.Println("Application terminated!")
}
