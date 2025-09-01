package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber"
	"github.com/heyavanindra/crm-golang/database"
	"github.com/heyavanindra/crm-golang/lead"
	"github.com/jinzhu/gorm"
)

func setupRoutes(app *fiber.App) {
	app.Get("/api/lead", lead.GetLeads)
	app.Get("/api/lead/:id", lead.GetLead)
	app.Post("/api/lead", lead.NewLead)
	app.Delete("/api/lead/:id", lead.DeleteLead)
}

func initDataBase() {
	var err error
	database.DBConn, err = gorm.Open("mysql", "avanindra:heyavanindra@tcp(127.0.0.1:3306)/simplerest?charset=utf8&parseTime=True&loc=Local")
	if err != nil {
		panic("failed to connect database")
	}
	fmt.Println("connection opened to database")
	database.DBConn.AutoMigrate(&lead.Lead{})
	fmt.Println("Database Migrated")
}

func main() {
	fmt.Println("hello world")
	app := fiber.New()
	defer database.DBConn.Close()
	initDataBase()
	setupRoutes(app)

	log.Println("Server is running on port 8080")
	app.Listen("8080")
}
