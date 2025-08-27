package handlers

import (
	"database/sql"
	"fmt"

	"github.com/gin-gonic/gin"
)

type Contact struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type Handler struct {
	DB *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		DB: db,
	}
}
func (h *Handler) CreateContactHandler(c *gin.Context) {
	// read the contact data from the request body [gin]
	var newContact Contact
	fmt.Println("newContact 1 : ", newContact)
	if err := c.ShouldBindJSON(&newContact); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}
	fmt.Println("newContact 2 : ", newContact)
	// validate the contact data

	// insert the contact data into the database [database/sql]
	rows, err := h.DB.Query("INSERT into contacts (id, name, email, phone) values ($1, $2, $3, $4)", newContact.ID, newContact.Name, newContact.Email, newContact.Phone)
	if err != nil {
		fmt.Println("Error while inserting data: ", err)
		c.JSON(500, gin.H{"error": "Failed to create contact"})
		return
	}
	defer rows.Close()
	// return the created contact data as JSON response [gin]

}
func (h *Handler) ListContactsHandler(c *gin.Context) {
	// fetch all contacts from the database [database/sql]
	rows, err := h.DB.Query("SELECT id, name, email, phone FROM contacts")
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch contacts"})
		fmt.Println("Error while fetching data: ", err)
		return
	}
	defer rows.Close()
	fmt.Println("rows : ", rows)
	// iterate over the rows and build a list of contacts

	var contacts []Contact
	for rows.Next() {
		var contact Contact
		if err := rows.Scan(&contact.ID, &contact.Name, &contact.Email, &contact.Phone); err != nil {
			c.JSON(500, gin.H{"error": "Failed to scan contact"})
			return
		}
		contacts = append(contacts, contact)
	}
	// return the list of contacts as JSON response []
	c.JSON(200, contacts)

}

func (h *Handler) UpdateContactHandler(c *gin.Context) {
	// read the contact ID from the URL parameters [gin]
	id := c.Param("id")
	// read the updated contact data from the request body [gin]
	// You should also bind the JSON to a Contact struct
	var updatedContact Contact
	if err := c.ShouldBindJSON(&updatedContact); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}
	// Get the contact ID from the URL

	// update the contact data in the database [database/sql]
	_, err := h.DB.Exec("UPDATE contacts SET name=$1, email=$2, phone=$3 WHERE id=$4", updatedContact.Name, updatedContact.Email, updatedContact.Phone, id)
	if err != nil {
		fmt.Println("Error while updating data: ", err)
		c.JSON(500, gin.H{"error": "Failed to update contact"})
		return
	}
	// return the updated contact data as JSON response [gin]
	c.JSON(200, updatedContact)
}

func (h *Handler) DeleteContactHandler(c *gin.Context) {
	// read the contact ID from the URL parameters [gin]
	id := c.Param("id")
	// delete the contact from the database [database/sql]
	_, err := h.DB.Exec("DELETE FROM contacts WHERE id=$1", id)
	if err != nil {
		fmt.Println("Error while deleting data: ", err)
		c.JSON(500, gin.H{"error": "Failed to delete contact"})
		return
	}
	// return a success message as JSON response
	c.JSON(200, gin.H{"message": "Contact deleted successfully"})
}
