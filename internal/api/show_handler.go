package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/evandrorm89/FanFlex-Backend-Go/internal/middleware"
	"github.com/evandrorm89/FanFlex-Backend-Go/internal/store"
	"github.com/evandrorm89/FanFlex-Backend-Go/internal/utils"
	"github.com/go-chi/chi/v5"
)

type ShowHandler struct {
	showStore store.ShowStore
}

func NewShowHandler(showStore store.ShowStore) *ShowHandler {
	return &ShowHandler{
		showStore: showStore,
	}
}

func (wh *ShowHandler) HandleGetShowByID(w http.ResponseWriter, r *http.Request) {
	paramsWorkoutID := chi.URLParam(r, "id")
	if paramsWorkoutID == "" {
		http.NotFound(w, r)
		return
	}

	workoutID, err := strconv.Atoi(paramsWorkoutID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	fmt.Fprint(w, "this is the workout with ID: ", workoutID)
}

func (wh *ShowHandler) HandleCreateShow(w http.ResponseWriter, r *http.Request) {
	var show store.Show
	err := json.NewDecoder(r.Body).Decode(&show)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "failed to create show", http.StatusInternalServerError)
		return
	}

	currentUser := middleware.GetUser(r)
	if currentUser == nil || currentUser == store.AnonymousUser {
		utils.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "you must be logged in"})
		return
	}

	// TODO: check if the venue id matches
	// show.UserID = currentUser.ID
	// showOwner := wh.showStore.GetShowOwner(showId)
	// if showOwner != currentUser.ID {
	// http.StatusForbidden
	// }

	createdShow, err := wh.showStore.CreateShow(&show)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "failed to create show", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(createdShow)
}
