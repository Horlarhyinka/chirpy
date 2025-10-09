package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	"github.com/Horlarhyinka/chirpy/internal/database"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	FileserverHits atomic.Int32
	Db *database.Queries
	Platform string
}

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
}

func (conf *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conf.FileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func ReadinessHandler(res http.ResponseWriter, req *http.Request) {
	res.Header().Add("Content-Type", "text/plain; charset=utf-8")
	res.WriteHeader(200)
	body := "OK"
	bodyData, err := json.Marshal(body)
	if err != nil {
		fmt.Println("failed to convert to byte")
	}
	res.Write(bodyData)
}

func GetHits(cfg *apiConfig) func(http.ResponseWriter, *http.Request) {
	return func(res http.ResponseWriter, req *http.Request) {
		fileContent, err := os.ReadFile("./admin/metrics.html"); if err != nil{
		res.Header().Add("Content-Type", "text/plain")
		res.WriteHeader(500)
		res.Write([]byte{})
		}
		body := fmt.Sprintf(string(fileContent), cfg.FileserverHits.Load())
		res.Header().Add("Content-Type", "text/html; charset=utf-8")
		res.WriteHeader(200)
		res.Write([]byte(body))
	}
}

func HandleGetChirps(cfg *apiConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request){
		chirps, err := cfg.Db.GetAllChirps(r.Context()); if err != nil {
			if err == sql.ErrNoRows{
				respondWithJSON(w, 200, []Chirp{})
				return
			}
			respondWithError(w, 500, "Internal server error")
			return
		}
		chirpsResponse := make([]Chirp, len(chirps))
		for i, ch := range chirps {
			chirpsResponse[i] =  Chirp{
				ID: ch.ID.String(),
				UserId: ch.UserID.String(),
				Body: ch.Body,
				CreatedAt: ch.CreatedAt.Time.String(),
				UpdatedAt: ch.UpdatedAt.Time.String(),
			}
		}
		respondWithJSON(w, 200, chirpsResponse)
	}
}

func HandleGetChirp(cfg *apiConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		chirpId, err := uuid.Parse(r.PathValue("chirpID")); if err != nil {
			respondWithError(w, 400, "Invalid chirp ID")
			return
		}
		chirp, err := cfg.Db.GetChirpById(r.Context(), chirpId); if err != nil {
			if err == sql.ErrNoRows {
				respondWithError(w, 404, "Chirp not found")
				return
			}
			respondWithError(w, 500, "Internal server error")
			return
		}
		data := Chirp{
			ID: chirp.ID.String(),
			UserId: chirp.UserID.String(),
			Body: chirp.Body,
			CreatedAt: chirp.CreatedAt.Time.String(),
			UpdatedAt: chirp.UpdatedAt.Time.String(),
		}
		respondWithJSON(w, 200, data)
	}
}

func ResetUsers(cfg *apiConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Platform != "dev"{
			respondWithError(w, 403, "Forbidden")
			return
		}
		_, err := cfg.Db.CleareUsers(r.Context()); if err !=nil{
			fmt.Println("Error clearing users:",err)
			respondWithError(w, 500, "Internal Server error")
			return
		}
		resData := struct{
			Message string `json:"message"`
		}{
			Message: "Users deleted successfully",
		}
		respondWithJSON(w, 200, resData)
		
	}
}

func respondWithError(w http.ResponseWriter, code int, msg string){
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

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}){
	w.WriteHeader(code)
	w.Header().Add("Content-Type", "application/json")
	resPayload, err := json.Marshal(&payload); if err != nil{
		respondWithError(w, 500, "Something went wrong")
		return
	}
	w.Write(resPayload)
}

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
		respondWithError(w, 500, "Something went wrong")
		return
	}
	if len(params.Body)>140{
		respondWithError(w, 400, "Chirp is too long")
		return
	}
	resData := responseparameter{
		Valid: true,
		CleanedBody: CleanChirp(params.Body),
	}
	respondWithJSON(w, 200, resData)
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

func HandleCreateUser(s *apiConfig)func (http.ResponseWriter, *http.Request){
	return func (w http.ResponseWriter, r *http.Request){
		reqBody := struct{
			Email string `json:"email"`
		}{}
		defer r.Body.Close()
		reqData, err := io.ReadAll(r.Body); if err != nil {
			respondWithError(w, 500, "Internal server error")
			return
		}
		err = json.Unmarshal(reqData, &reqBody); if err != nil {
			respondWithError(w, 500, "Internal server error")
			return
		}
		_, err = s.Db.GetUserByEmail(r.Context(), reqBody.Email); if err == nil || err != sql.ErrNoRows{
			respondWithError(w, 400, "Email is taken")
			return
		}
		NewUserParam := database.CreateUserParams{
			Email: reqBody.Email,
			ID: uuid.New(),
		}

		user, err := s.Db.CreateUser(r.Context(), NewUserParam); if err != nil {
			respondWithError(w, 500, "Failed to create user")
			return
		}
		resParam := User{
			Email: user.Email,
			CreatedAt: user.CreatedAt.Time.String(),
			UpdatedAt: user.UpdatedAt.Time.String(),
			ID: user.ID.String(),
		}
		respondWithJSON(w, 201, resParam)
		
	}
}

func HandleCreateChirp(cfg *apiConfig)func (http.ResponseWriter, *http.Request){
	return func (w http.ResponseWriter, r *http.Request){
		reqParams := struct{
			Body string `json:"body"`
			UserId string `json:"user_id"`
		}{}
		defer r.Body.Close()
		decoder := json.NewDecoder(r.Body)
		err := decoder.Decode(&reqParams); if err != nil {
			respondWithError(w, 500, "Internal server error")
			return
		}
		if len(reqParams.Body) == 0{
			respondWithError(w, 400, "Chirp body can not be empty")
			return
		}
		if len(reqParams.Body) > 140{
			respondWithError(w, 400, "Chirp is too long")
			return
		}
		reqParams.Body = CleanChirp(reqParams.Body)
		userUUID, err := uuid.Parse(reqParams.UserId)
		if err != nil {
			respondWithError(w, 400, "Invalid user_id format")
			return
		}
		targetUser, err := cfg.Db.GetUserById(r.Context(), userUUID); if err != nil {
			respondWithError(w, 400, "User not found")
			return
		}
		createChirpParam := database.CreateChirpParams{
			ID: uuid.New(),
			Body: reqParams.Body,
			UserID: targetUser.ID,
		}
		newChirp, err := cfg.Db.CreateChirp(r.Context(), createChirpParam); if err != nil {
			respondWithError(w, 500, "internal server error")
			return
		}
		resParam := Chirp{
			ID: newChirp.ID.String(),
			Body: newChirp.Body,
			UserId: newChirp.UserID.String(),
			CreatedAt: newChirp.CreatedAt.Time.String(),
			UpdatedAt: newChirp.UpdatedAt.Time.String(),
		}
		respondWithJSON(w, 201, resParam)
	}
}

func main() {

	godotenv.Load(".env")
	dbUrl := os.Getenv("DB_URL")
	db, err := sql.Open("postgres",dbUrl); if err != nil{
		fmt.Println("Unable to start database:", err)
		os.Exit(1)
		return
	}
	dbQueries := database.New(db)
	
	mux := http.NewServeMux()
	apiConfig := apiConfig{
		Db: dbQueries,
		Platform: os.Getenv("PLATFORM"),
	}
	mux.Handle("GET /api/chirps/{chirpID}", http.HandlerFunc(HandleGetChirp(&apiConfig)))
	mux.Handle("POST /api/chirps", http.HandlerFunc(HandleCreateChirp(&apiConfig)))
	mux.Handle("GET /api/chirps", http.HandlerFunc(HandleGetChirps(&apiConfig)))
	mux.Handle("POST /api/users", http.HandlerFunc(HandleCreateUser(&apiConfig)))
	mux.Handle("GET /api/healthz", http.HandlerFunc(ReadinessHandler))
	mux.Handle("GET /admin/metrics", http.HandlerFunc(GetHits(&apiConfig)))
	mux.Handle("POST /admin/reset", http.HandlerFunc(ResetUsers(&apiConfig)))
	mux.Handle("POST /api/validate_chirp", http.HandlerFunc(ValidateChirpHandle))
	mux.Handle("/assets/", http.StripPrefix("/assets", http.FileServer(http.Dir("./assets"))))
	mux.Handle("/app/", http.StripPrefix("/app", apiConfig.middlewareMetricsInc(http.FileServer(http.Dir(".")))))
	server := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}
	server.ListenAndServe()
}
