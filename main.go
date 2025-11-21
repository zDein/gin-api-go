package main

import (
	"github.com/zdein/gin-api-go/db"
	"github.com/zdein/gin-api-go/routes"
)

func main() {
	db.DatabaseConnection()
	routes.HandleRequests()
}
