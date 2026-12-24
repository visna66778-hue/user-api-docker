package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"user-api/internal/activity"
	"user-api/internal/models"
	"user-api/internal/storage"
	"user-api/internal/utils"
)

// API contains the dependencies shared by HTTP route handlers.
type API struct {
	users  storage.UserRepository
	active activity.Manager
}

// NewAPI builds an API handler set using the supplied user repository.
func NewAPI(users storage.UserRepository) *API {
	return &API{users: users}
}

// AddUser handles POST /adduser.
func (a *API) AddUser(w http.ResponseWriter, r *http.Request) {
	var input models.CreateUserRequest
	if err := utils.DecodeJSON(w, r, &input); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, models.ErrorResponse{
			Error: "Request body must be a valid JSON object with a name",
		})
		return
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		utils.WriteJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "name must be a nonempty string"})
		return
	}

	user, err := a.users.CreateUser(r.Context(), name)
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "could not create user"})
		return
	}
	utils.WriteJSON(w, http.StatusCreated, user)
}

// GetUser handles GET /user/{uid}.
func (a *API) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("uid"), 10, 64)
	if err != nil || id < 1 {
		utils.WriteJSON(w, http.StatusNotFound, models.ErrorResponse{Error: "notfound"})
		return
	}

	user, err := a.users.FindUser(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSON(w, http.StatusNotFound, models.ErrorResponse{Error: "notfound"})
		return
	}
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "could not read user"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, user)
}

// Activate handles GET /activate/{uid}.
func (a *API) Activate(w http.ResponseWriter, r *http.Request) {
	active := a.active.Add(r.PathValue("uid"))
	utils.WriteJSON(w, http.StatusOK, models.ActiveUsersResponse{
		Status: "active",
		Active: active,
	})
}

// Slow handles GET /slow and computes the original loop result in constant time.
func (a *API) Slow(w http.ResponseWriter, _ *http.Request) {
	result := int64(999_999*1_000_000/2) * int64(99*100/2)
	utils.WriteJSON(w, http.StatusOK, models.SlowResponse{Result: result})
}

// Wrong handles GET /wrong and returns the sample JSON response.
func (a *API) Wrong(w http.ResponseWriter, _ *http.Request) {
	utils.WriteJSON(w, http.StatusOK, models.ExampleResponse{Message: "ok", Data: 10})
}
