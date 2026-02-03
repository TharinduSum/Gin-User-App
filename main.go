package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// User model (represents users table)
type User struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Age      int    `json:"age"`
	Email    string `json:"email,omitempty"` // Will not be shown if empty
	Password string `json:"-"`               // Hidden from JSON response
}

// Method to update user email
func (u *User) SetEmail(new_email string) {
	u.Email = new_email
}

// Global database variable
var DB *gorm.DB

// ConnectDatabase initializes the database connection
func ConnectDatabase() {

	// Database connection string
	dsn := "tharindu:pass123@tcp(localhost:3306)/my_gin_app?charset=utf8mb4&parseTime=True&loc=Local"

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}

	fmt.Println("Successfully connected to the database")
	DB = database

	// Automatically create/update the users table
	database.AutoMigrate(&User{})
}

func main() {

	// Connect to database
	ConnectDatabase()

	// Create Gin router
	r := gin.Default()

	// GET /users - Fetch all users
	r.GET("/users", func(c *gin.Context) {
		var users []User // Slice to store multiple users

		// Fetch all users from the database (SELECT * FROM users)
		result := DB.Find(&users)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve data",
			})
			return
		}

		// Return users as JSON response
		c.JSON(http.StatusOK, gin.H{"data": users})
	})

	// POST /users - Create a new user
	r.POST("/users", func(c *gin.Context) {
		var input User

		// Bind incoming JSON data to User struct
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		// Create user record in the database
		result := DB.Create(&input)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to insert data",
			})
			return
		}

		// Return the created user
		c.JSON(http.StatusOK, gin.H{"data": input})
	})

	// Start the server on port 8080
	r.Run(":8080")
}
