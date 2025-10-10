package util

import (
	"encoding/json"
	"net/http"

	"github.com/Horlarhyinka/chirpy/internal/database"
)


type Chirp struct {
	ID string `json:"id"`
	Body string `json:"body"`
	UserId string `json:"user_id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type User struct{
	Email string `json:"email"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	ID string `json:"id"`
	Token string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	IsChirpyRed bool `json:"is_chirpy_red"`
}

func ParseUser(user database.User)*User{
	return &User{
		ID: user.ID.String(),
		Email: user.Email,
		CreatedAt: user.CreatedAt.Time.String(),
		UpdatedAt: user.UpdatedAt.Time.String(),
		IsChirpyRed: user.IsChirpyRed,
	}
}

func ParseChirp(chirp database.Chirp)*Chirp{
	return &Chirp{
		ID: chirp.ID.String(),
		UserId: chirp.UserID.String(),
		Body: chirp.Body,
		CreatedAt: chirp.CreatedAt.Time.String(),
		UpdatedAt: chirp.UpdatedAt.Time.String(),
	}
}


func RespondWithError(w http.ResponseWriter, code int, msg string){
	w.WriteHeader(code)
	w.Header().Add("Content-Type", "application/json")
	type errorparameter struct{
		Error string `json:"error"`
	}
	errorParam := errorparameter{
		Error: msg,
	}
	data, err := json.Marshal(errorParam); if err != nil {
		w.Write([]byte(msg))
		return 
	}
	w.Write(data)
}

func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}){
	w.WriteHeader(code)
	w.Header().Add("Content-Type", "application/json")
	resPayload, err := json.Marshal(&payload); if err != nil{
		RespondWithError(w, 500, "Something went wrong")
		return
	}
	w.Write(resPayload)
}
