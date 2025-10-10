package auth

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Horlarhyinka/chirpy/internal/config"
	"github.com/Horlarhyinka/chirpy/internal/database"
	"github.com/Horlarhyinka/chirpy/internal/util"
	"github.com/google/uuid"
)

func ResetUsers(cfg *config.ApiConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Platform != "dev"{
			util.RespondWithError(w, 403, "Forbidden")
			return
		}
		_, err := cfg.Db.CleareUsers(r.Context()); if err !=nil{
			fmt.Println("Error clearing users:",err)
			util.RespondWithError(w, 500, "Internal Server error")
			return
		}
		resData := struct{
			Message string `json:"message"`
		}{
			Message: "Users deleted successfully",
		}
		util.RespondWithJSON(w, 200, resData)
	}
}

func HandleCreateUser(s *config.ApiConfig)func (http.ResponseWriter, *http.Request){
	return func (w http.ResponseWriter, r *http.Request){
		reqBody := struct{
			Email string `json:"email"`
			Password string `json:"password"`
		}{}
		defer r.Body.Close()
		reqData, err := io.ReadAll(r.Body); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		err = json.Unmarshal(reqData, &reqBody); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		if len(reqBody.Password) < 5 {
			util.RespondWithError(w, 400, "Password length must be greater than or equal to 6")
			return
		}
		hashedPwd, err := util.HashPassword(reqBody.Password); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		_, err = s.Db.GetUserByEmail(r.Context(), reqBody.Email); if err == nil || err != sql.ErrNoRows{
			util.RespondWithError(w, 400, "Email is taken")
			return
		}
		NewUserParam := database.CreateUserParams{
			Email: reqBody.Email,
			ID: uuid.New(),
			HashedPassword: hashedPwd,
		}

		user, err := s.Db.CreateUser(r.Context(), NewUserParam); if err != nil {
			util.RespondWithError(w, 500, "Failed to create user")
			return
		}
		resParam := util.ParseUser(user)
		util.RespondWithJSON(w, 201, *resParam)
		
	}
}

func HandleUserLogin(s *config.ApiConfig) func(http.ResponseWriter, *http.Request) {
	return func (w http.ResponseWriter, r *http.Request){
		reqBody := struct{
			Email string `json:"email"`
			Password string `json:"password"`
			ExpiresInSeconds int `json:"expires_in_seconds"`
		}{}
		defer r.Body.Close()

		decoder := json.NewDecoder(r.Body)
		err := decoder.Decode(&reqBody); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		user, err := s.Db.GetUserByEmail(r.Context(), reqBody.Email); if err != nil{
			if err == sql.ErrNoRows {
				util.RespondWithError(w, 401, "Incorrect email or password")
				return
			}
			util.RespondWithError(w, 500, "Internal server error")
			fmt.Println(err)
			return 
		}
		pwdCorrect, err := util.ComparePassword(reqBody.Password, user.HashedPassword); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			fmt.Println(err)
			return
		}
		if !pwdCorrect{
			util.RespondWithError(w, 401, "Incorrect email or password")
			return
		}
		token, err := util.CreateJWT(user.ID.String(), reqBody.ExpiresInSeconds); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
		}
		rTokenParams := database.CreateRefreshParams{
			ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
			UserID: user.ID,
		}
		refreshToken, err := s.Db.GetActiveRefreshTokenByUserId(r.Context(), user.ID); if err != nil{
			if err == sql.ErrNoRows {
				generatedToken, err := util.GenerateRefreshToken(); if err != nil{
					util.RespondWithError(w, 500, "Internal Server Error")
					fmt.Println(err)
					return
				}
				rTokenParams.Token = generatedToken

				refreshToken, err = s.Db.CreateRefresh(r.Context(), rTokenParams);
				if err != nil {
					util.RespondWithError(w, 500, "Internal Server Error")
					fmt.Println(err)
					return
				}
			}else{
			util.RespondWithError(w, 500, "Internal Server Error")
			fmt.Println(err)
			return

			}
		}

		nullTime := time.Time{}
		if refreshToken.RevokedAt.Time != nullTime{
			generatedToken, err := util.GenerateRefreshToken(); if err != nil{
				util.RespondWithError(w, 500, "Internal Server Error")
				fmt.Println(err)
				return
			}
			rTokenParams.Token = generatedToken
			refreshToken, err = s.Db.CreateRefresh(r.Context(), rTokenParams);
				if err != nil {
					util.RespondWithError(w, 500, "Internal Server Error")
					fmt.Println(err)
					return
				}
		}

		resData := util.User{
			ID: user.ID.String(),
			Email: user.Email,
			CreatedAt: user.CreatedAt.Time.String(),
			UpdatedAt: user.UpdatedAt.Time.String(),
			Token: token,
			RefreshToken: refreshToken.Token,
			IsChirpyRed: user.IsChirpyRed,
		}
		util.RespondWithJSON(w, 200, resData)

	}
}

func HandleRefreshToken(conf *config.ApiConfig) func(http.ResponseWriter, *http.Request){
	return func (w http.ResponseWriter, r *http.Request){
		token, err := util.GetBearerToken(r.Header); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
		}
		refreshToken, err := conf.Db.GetRefreshToken(r.Context(), token); if err != nil{
			if err == sql.ErrNoRows{
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
			}
			util.RespondWithError(w, 500, "Internal server error")
			fmt.Println(err)
			return
		}
		nullTime := time.Time{}
		if refreshToken.ExpiresAt.Before(time.Now()) || refreshToken.RevokedAt.Time != nullTime{
			util.RespondWithError(w, 401, "Authentication failed: Token expired")
			fmt.Println(err)
			return
		}
		accessToken, err := util.CreateJWT(refreshToken.UserID.String(), 0); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
		}
		data := struct{
			Token string `json:"token"`
		}{
			Token: accessToken,
		}
		util.RespondWithJSON(w, 200, data)

	}
}

func HandleRevokeToken(conf *config.ApiConfig) func(http.ResponseWriter, *http.Request) {
	return func (w http.ResponseWriter, r *http.Request){
		token, err := util.GetBearerToken(r.Header); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
		}
		refreshToken, err := conf.Db.GetRefreshToken(r.Context(), token); if err != nil{
			if err == sql.ErrNoRows{
				util.RespondWithError(w, 404, "Token not found")
				return
			}
			util.RespondWithError(w, 500, "Internal server error")
			fmt.Println(err)
			return
		}
		revokedToken, err := conf.Db.RevokeToken(r.Context(), refreshToken.Token); if err != nil{
			util.RespondWithError(w, 500, "Internal server error")
			fmt.Println(err)
			return
		}
		fmt.Printf("revoked user with ID %v token.", revokedToken.UserID)
		data := struct{
			Message string `json:"message"`
		}{
			Message: "Token revoked",
		}
		util.RespondWithJSON(w, 204, data)
	}
}

func HandleUpdateUser(conf *config.ApiConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		userPointer, err := conf.GetUserFromRequestCtx(r); if err != nil {
			util.RespondWithError(w, 402, "Authentication failed")
			return
		}
		reqBody := struct{
			Email string `json:"email"`
			Password string `json:"password"`
		}{}
		defer r.Body.Close()

		decoder := json.NewDecoder(r.Body)
		err = decoder.Decode(&reqBody); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		user := *userPointer
		userUUID, _ := uuid.Parse(user.ID)
		hashedPassword, err := util.HashPassword(reqBody.Password); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed. Password is invalid")
			return
		}
		updateUserParam := database.UpdateUserParams{
			ID: userUUID,
			Email: reqBody.Email,
			HashedPassword: hashedPassword,
		}
		updatedUser, err := conf.Db.UpdateUser(r.Context(), updateUserParam); if err != nil{
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		data := util.ParseUser(updatedUser)
		util.RespondWithJSON(w, 200, *data)
	}
}