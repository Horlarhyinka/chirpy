package util

import (
	"net/http"
	"encoding/json"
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