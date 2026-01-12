package handlers

import (
	"net/http"
	"strconv"

	"Crud_API/config"
	"Crud_API/models"

	"github.com/gin-gonic/gin"
)

// GET all users
func GetUsers(c *gin.Context) {
	rows, _ := config.DB.Query("SELECT id, name, email FROM userzs")
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Name, &u.Email)
		users = append(users, u)
	}

	c.JSON(http.StatusOK, users)
}

// GET single user by ID
func GetUserByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var user models.User
	err := config.DB.QueryRow("SELECT id, name, email FROM userzs WHERE id=$1", id).
		Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		c.JSON(404, gin.H{"message": "User not found"})
		return
	}

	c.JSON(200, user)
}

// POST create user
func CreateUser(c *gin.Context) {
	var user models.User
	c.BindJSON(&user)

	config.DB.Exec(
		"INSERT INTO userzs(name, email) VALUES($1,$2)",
		user.Name, user.Email,
	)

	c.JSON(http.StatusCreated, gin.H{"message": "User created"})
}

// PUT update user
func UpdateUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var user models.User
	c.BindJSON(&user)

	config.DB.Exec(
		"UPDATE userzs SET name=$1, email=$2 WHERE id=$3",
		user.Name, user.Email, id,
	)

	c.JSON(http.StatusOK, gin.H{"message": "User updated"})
}

// DELETE user
func DeleteUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	config.DB.Exec(
		"DELETE FROM userzs WHERE id=$1", id,
	)

	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}


