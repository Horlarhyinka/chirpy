package webhook

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"

	"github.com/Horlarhyinka/chirpy/internal/config"
	"github.com/Horlarhyinka/chirpy/internal/util"
	"github.com/google/uuid"
)

type reqBodyType struct{
	Event string `json:"event"`
	Data struct{
		UserID string `json:"user_id"`
	} `json:"data"`
}

func ChirpyRedWebhookHandler(cfg *config.ApiConfig)func (http.ResponseWriter, *http.Request) {
	return func (w http.ResponseWriter, r *http.Request) {
		body := reqBodyType{}
		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()
		err := decoder.Decode(&body); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		if body.Event != "user.upgraded" {
			util.RespondWithJSON(w, 204, struct{}{})
			return
		}
		apiKey, err := util.GetApiKey(r.Header, "ApiKey"); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			return
		}
		if apiKey != os.Getenv("POLKA_API_KEY"){
			util.RespondWithError(w, 401, "Authentication failed")
			return
		}
		userUUID, err := uuid.Parse(body.Data.UserID); if err != nil {
			util.RespondWithError(w, 400, "Invalid user ID")
			return
		}
		user, err := cfg.Db.GetUserById(r.Context(), userUUID); if err != nil {
			if err == sql.ErrNoRows{
				util.RespondWithError(w, 404, "User not found")
				return
			}
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		updatedUser, err := cfg.Db.EnableChirpyRed(r.Context(), user.ID); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		data := util.ParseUser(updatedUser)
		util.RespondWithJSON(w, 204, *data)
	}
}