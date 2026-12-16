package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Pempho-Mackson-Kapulula/chirpy/internal/auth"
	"github.com/google/uuid"
)

func (cfg *Config) HandlePolkaRequests(w http.ResponseWriter, r *http.Request) {
	type Parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	//API Key validation
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "something went wrong, couldn't get api key")
		return
	}

	if apiKey != cfg.PolkaKey {
		respondWithError(w, http.StatusUnauthorized, "invalid api kei")
		return
	}
	//decode request
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong")
		return
	}

	if params.Event != "user.upgraded" {
		// Send a 204 No Content status code with no body
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, err := uuid.Parse(params.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	_, err = cfg.DB.UpgradeUserToRed(r.Context(), userID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "user id not found")
		return
	} else if err != nil {
		respondWithError(w, http.StatusInternalServerError, "couldn't check user id")
		return
	}

	w.WriteHeader(http.StatusNoContent)

}
