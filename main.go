package main

import (
	"go-api/db"
	"go-api/handlers"

	"github.com/gin-gonic/gin"

	_ "github.com/lib/pq"
)

func main() {
	db, err := db.InitDB()
	if err != nil {
		panic(err)
	}
	r := gin.Default()
	h := handlers.NewHandler(db)
	r.POST("/contact", h.CreateContactHandler)
	r.GET("/contacts", h.ListContactsHandler)
	r.PUT("/contact/:id", h.UpdateContactHandler)
	r.DELETE("/contacts/:id", h.DeleteContactHandler)
	r.Run(":3000")

}
