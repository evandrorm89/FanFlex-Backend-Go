package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"

	"github.com/evandrorm89/FanFlex-Backend-Go/internal/store"
	"github.com/evandrorm89/FanFlex-Backend-Go/internal/utils"
)

type registerUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     int    `json:"role"`
}

type UserHandler struct {
	userStore store.UserStore
	logger    *log.Logger
}

func NewUserHandler(userStore store.UserStore, logger *log.Logger) *UserHandler {
	return &UserHandler{
		userStore: userStore,
		logger:    logger,
	}
}

func (h *UserHandler) validateRegisterRequest(req *registerUserRequest) error {
	if req.Username == "" {
		return errors.New("username is required")
	}

	if len(req.Username) > 50 {
		return errors.New("username must be less than 50 characters")
	}

	if req.Email == "" {
		return errors.New("email is required")
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(req.Email) {
		return errors.New("invalid email format")
	}

	if req.Password == "" {
		return errors.New("password is required")
	}

	if req.Role < 1 || req.Role > 3 {
		return errors.New("role must be 1 (admin), 2 (venue), or 3 (artist)")
	}

	return nil
}

func (h *UserHandler) HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req registerUserRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.Printf("ERROR: decodingCreateUser: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request sent"})
		return
	}

	err = h.validateRegisterRequest(&req)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	user := &store.User{
		UserName: req.Username,
		Email:    req.Email,
		Role:     req.Role,
	}

	err = user.PasswordHash.Set(req.Password)
	if err != nil {
		h.logger.Printf("ERROR: hashingPassword: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	createdUser, err := h.userStore.CreateUser(user)
	if err != nil {
		h.logger.Printf("ERROR: createUser: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusCreated, createdUser)
}

func (wh *UserHandler) HandleGetUserByID(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Printf("ERROR: readIDParam: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user ID"})
		return
	}

	user, err := wh.userStore.GetUserByID(userID)
	if err != nil {
		wh.logger.Printf("ERROR: getUserByID: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusOK, user)
}

func (wh *UserHandler) HandleUpdateUserByID(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Printf("ERROR: readIDParam: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user ID"})
		return
	}

	existingUser, err := wh.userStore.GetUserByID(userID)
	if err != nil {
		wh.logger.Printf("ERROR: getUserByID: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	if existingUser == nil {
		http.NotFound(w, r)
		return
	}

	var updateUserRequest struct {
		UserName     *string `json:"username"`
		Email        *string `json:"email"`
		PasswordHash *string `json:"password_hash"`
		Role         *int    `json:"role"`
	}

	err = json.NewDecoder(r.Body).Decode(&updateUserRequest)
	if err != nil {
		wh.logger.Printf("ERROR: decodingUpdateRequest: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
		return
	}

	if updateUserRequest.UserName != nil {
		existingUser.UserName = *updateUserRequest.UserName
	}

	if updateUserRequest.Email != nil {
		existingUser.Email = *updateUserRequest.Email
	}

	// if updateUserRequest.PasswordHash != nil {
	// 	existingUser.PasswordHash = *updateUserRequest.PasswordHash
	// }

	if updateUserRequest.Role != nil {
		existingUser.Role = *updateUserRequest.Role
	}

	err = wh.userStore.UpdateUser(existingUser)
	if err != nil {
		wh.logger.Printf("ERROR: updateUser: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusOK, existingUser)
}

func (wh *UserHandler) HandleDeleteUserByID(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Printf("ERROR: readIDParam: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user ID"})
		return
	}

	err = wh.userStore.DeleteUser(userID)
	if err == sql.ErrNoRows {
		wh.logger.Printf("ERROR: readIDParam: %v", err)
		utils.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	if err != nil {
		wh.logger.Printf("ERROR: readIDParam: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusNoContent, map[string]string{"message": "user deleted successfully"})
}
