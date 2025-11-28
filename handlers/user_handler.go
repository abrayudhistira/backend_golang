package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"backend_golang/config"
	"backend_golang/models"
	"backend_golang/utils"

	//"backend_golang/utils"

	"github.com/gorilla/mux"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	log.Println("[DEBUG] CreateUser called")
	db, _ := config.ConnectDB()
	defer db.Close()

	var user models.User
	json.NewDecoder(r.Body).Decode(&user)
	log.Printf("[DEBUG] Request body: %+v\n", user)

	_, err := db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", user.Name, user.Email)
	if err != nil {
		log.Printf("[DEBUG] Error creating user: %v\n", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}
	log.Println("[DEBUG] User created successfully")
	utils.RespondJSON(w, http.StatusCreated, map[string]string{"message": "User created"})
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	log.Println("[DEBUG] GetUser called")
	db, _ := config.ConnectDB()
	defer db.Close()

	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])
	log.Printf("[DEBUG] Get user with id: %d\n", id)

	row := db.QueryRow("SELECT * FROM users WHERE id = ?", id)
	var user models.User
	err := row.Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		log.Printf("[DEBUG] Error getting user: %v\n", err)
		utils.RespondError(w, http.StatusNotFound, "User not found")
		return
	}
	log.Printf("[DEBUG] User found: %+v\n", user)
	utils.RespondJSON(w, http.StatusOK, user)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	log.Println("[DEBUG] UpdateUser called")
	db, _ := config.ConnectDB()
	defer db.Close()

	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])
	log.Printf("[DEBUG] Update user with id: %d\n", id)

	var user models.User
	json.NewDecoder(r.Body).Decode(&user)
	log.Printf("[DEBUG] Request body: %+v\n", user)

	_, err := db.Exec("UPDATE users SET name=?, email=? WHERE id=?", user.Name, user.Email, id)
	if err != nil {
		log.Printf("[DEBUG] Error updating user: %v\n", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update user")
		return
	}
	log.Println("[DEBUG] User updated successfully")
	utils.RespondJSON(w, http.StatusOK, map[string]string{"message": "User updated"})
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	log.Println("[DEBUG] DeleteUser called")
	db, _ := config.ConnectDB()
	defer db.Close()

	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])
	log.Printf("[DEBUG] Delete user with id: %d\n", id)

	_, err := db.Exec("DELETE FROM users WHERE id=?", id)
	if err != nil {
		log.Printf("[DEBUG] Error deleting user: %v\n", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}
	log.Println("[DEBUG] User deleted successfully")
	utils.RespondJSON(w, http.StatusOK, map[string]string{"message": "User deleted"})
}
