package chirp

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/Horlarhyinka/chirpy/internal/config"
	"github.com/Horlarhyinka/chirpy/internal/database"
	"github.com/Horlarhyinka/chirpy/internal/util"
	"github.com/google/uuid"
)

func ValidateChirpHandle(w http.ResponseWriter, r *http.Request){
	type parameters struct{
		Body string `json:"body"`
	}

	type responseparameter struct{
		Valid bool `json:"valid"`
		CleanedBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	params := parameters{}
	err := decoder.Decode(&params); if err != nil{
		util.RespondWithError(w, 500, "Something went wrong")
		return
	}
	if len(params.Body)>140{
		util.RespondWithError(w, 400, "Chirp is too long")
		return
	}
	resData := responseparameter{
		Valid: true,
		CleanedBody: CleanChirp(params.Body),
	}
	util.RespondWithJSON(w, 200, resData)
}

func CleanChirp(chirp string) string{
	
	bWords := []string{
		"kerfuffle",
		"sharbert",
		"fornax",
	}
	censored := "****"
	for _, w := range bWords{
		chirp = strings.ReplaceAll(chirp, w, censored)
		chirp = strings.ReplaceAll(chirp, strings.ToUpper(w), censored)
		title := strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		chirp = strings.ReplaceAll(chirp, title, censored)
	}
	return chirp
}


func HandleCreateChirp(cfg *config.ApiConfig)func (http.ResponseWriter, *http.Request){
	return func (w http.ResponseWriter, r *http.Request){
		reqParams := struct{
			Body string `json:"body"`
		}{}
		defer r.Body.Close()
		decoder := json.NewDecoder(r.Body)
		err := decoder.Decode(&reqParams); if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		if len(reqParams.Body) == 0{
			util.RespondWithError(w, 400, "Chirp body can not be empty")
			return
		}
		if len(reqParams.Body) > 140{
			util.RespondWithError(w, 400, "Chirp is too long")
			return
		}
		reqParams.Body = CleanChirp(reqParams.Body)
		targetUser, err := cfg.GetUserFromRequestCtx(r); if err != nil {
			fmt.Println(err)
			util.RespondWithError(w, 400, "User not found")
			return
		}
		userUUID, err := uuid.Parse((*targetUser).ID)
		if err != nil {
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		createChirpParam := database.CreateChirpParams{
			ID: uuid.New(),
			Body: reqParams.Body,
			UserID: userUUID,
		}
		newChirp, err := cfg.Db.CreateChirp(r.Context(), createChirpParam); if err != nil {
			util.RespondWithError(w, 500, "internal server error")
			return
		}
		resParam := util.ParseChirp(newChirp)
		util.RespondWithJSON(w, 201, *resParam)
	}
}

func HandleGetChirps(cfg *config.ApiConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request){

		var chirps []database.Chirp
		authorId := r.URL.Query().Get("author_id")
		sortAs := r.URL.Query().Get("sort")
		var err error
		if authorId != ""{
			authorUUID, err := uuid.Parse(authorId); if err != nil {
				util.RespondWithError(w, 400, "Invalid Author ID.")
				return
			}
			author, err := cfg.Db.GetUserById(r.Context(), authorUUID); if err != nil {
				if err == sql.ErrNoRows{
					util.RespondWithError(w, 404, "Author not found")
				}
				util.RespondWithError(w, 500, "Internal server error")
				return
			}
			chirps, err = cfg.Db.GetUserChirps(r.Context(), author.ID); if err != nil{
				if err == sql.ErrNoRows{
					util.RespondWithJSON(w, 200, []util.Chirp{})
					return
				}
				util.RespondWithError(w, 500, "Internal server error")
				return
			}

		}else{
		chirps, err = cfg.Db.GetAllChirps(r.Context()); if err != nil {
			if err == sql.ErrNoRows{
				util.RespondWithJSON(w, 200, []util.Chirp{})
				return
			}
			util.RespondWithError(w, 500, "Internal server error")
			return
		}	
		}
		
		chirpsResponse := make([]util.Chirp, len(chirps))

		if strings.ToUpper(sortAs) == "DESC"{
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.Time.After(chirps[j].CreatedAt.Time)
		})
		}
		for i, ch := range chirps {
			chirpsResponse[i] =  *util.ParseChirp(ch)
		}
		util.RespondWithJSON(w, 200, chirpsResponse)
	}
}

func HandleGetChirp(cfg *config.ApiConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		chirpId, err := uuid.Parse(r.PathValue("chirpID")); if err != nil {
			util.RespondWithError(w, 400, "Invalid chirp ID")
			return
		}
		chirp, err := cfg.Db.GetChirpById(r.Context(), chirpId); if err != nil {
			if err == sql.ErrNoRows {
				util.RespondWithError(w, 404, "Chirp not found")
				return
			}
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		data := util.ParseChirp(chirp)
		util.RespondWithJSON(w, 200, *data)
	}
}

func HandleDeleteChirp(cfg *config.ApiConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		userPointer, err := cfg.GetUserFromRequestCtx(r); if err != nil {
			util.RespondWithError(w, 400, "Authentication failed")
			return
		}
		chirpId := r.PathValue("chirpID")
		chirpUUID, err := uuid.Parse(chirpId); if err != nil {
			util.RespondWithError(w, 400, "Invalid chirp ID")
			return
		}
		userUUID, _ := uuid.Parse(userPointer.ID)
		chirp, err := cfg.Db.GetChirpById(r.Context(), chirpUUID); if err != nil {
			if err == sql.ErrNoRows {
				util.RespondWithError(w, 404, "Chirp not found")
				return
			}
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		if chirp.UserID != userUUID {
			util.RespondWithError(w, 403, "Forbidden")
			return
		}
		_, err = cfg.Db.DeleteChirp(r.Context(), chirpUUID); if err!= nil{
			util.RespondWithError(w, 500, "Internal server error")
			return
		}
		data := struct{}{}

		util.RespondWithJSON(w, 204, data)
	}
}