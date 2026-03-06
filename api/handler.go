package api

import (
	"encoding/json"
	"net/http"

	game "quiz_game/server"
)

type Request struct {
	UserID string `json:"user_id"`
	Answer string `json:"answer"`
}
type API struct {
	Engine *game.GameEngine
}

func NewAPI(engine *game.GameEngine) *API {
	return &API{Engine: engine}
}

type Response struct {
	UserID string `json:"user_id"`
	Answer string `json:"answer"`
}

func (a *API) SubmitHandler(w http.ResponseWriter, r *http.Request) {

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	a.Engine.ResponseChan <- game.Response{
		UserID: req.UserID,
		Answer: req.Answer,
	}

	w.WriteHeader(http.StatusOK)
}
