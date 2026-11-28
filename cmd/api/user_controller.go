// cmd/api/user_controller.go
package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"migrated-app/pkg/user_error"
	"migrated-app/pkg/handler"
	"migrated-app/pkg/model"
	"migrated-app/pkg/service"
	"migrated-app/pkg/repository"
	"github.com/labstack/echo/v4"
)

type UserController struct {
	UserService *service.UserService
}

func NewUserController(userService *service.UserService) *UserController {
	return &UserController{UserService: userService}
}

func (c *UserController) RegisterRoutes(r chi.Router) {
	r.Post("/save_user_data", c.saveUser)
	r.Get("/get_user_data", c.fetchUserList)
	r.Get("/get_user_data/{id}", c.fetchUserById)
	r.Delete("/delete_user_data/{id}", c.deleteUser)
	r.Put("/update_user_data/{id}", c.updateUser)
	r.Get("/get_user_name/name/{name}", c.getUserNameByName)
}

func (c *UserController) saveUser(w http.ResponseWriter, r *http.Request) {
	var user model.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	savedUser, err := c.UserService.SaveUser(r.Context(), &user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User data saved successfully!"})
}

func (c *UserController) fetchUserList(w http.ResponseWriter, r *http.Request) {
	users, err := c.UserService.FetchUserList(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

func (c *UserController) fetchUserById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := c.UserService.FetchUserById(r.Context(), intId)
	if err != nil {
		if errors.As(err, &error.UserNotFoundException{}) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

func (c *UserController) deleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := c.UserService.DeleteUser(r.Context(), intId); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User data deleted successfully!"})
}

func (c *UserController) updateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var user model.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedUser, err := c.UserService.UpdateUser(r.Context(), intId, &user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updatedUser)
}

func (c *UserController) getUserNameByName(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")

	user, err := c.UserService.GetUserByName(r.Context(), name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}