package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/Horlarhyinka/chirpy/internal/auth"
	"github.com/Horlarhyinka/chirpy/internal/chirp"
	"github.com/Horlarhyinka/chirpy/internal/config"
	"github.com/Horlarhyinka/chirpy/internal/webhook"
)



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

func GetHits(cfg *config.ApiConfig) func(http.ResponseWriter, *http.Request) {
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

func Configure(apiConfig *config.ApiConfig, mux *http.ServeMux){
		//webhooks
		mux.Handle("POST /api/polka/webhooks", http.HandlerFunc(webhook.ChirpyRedWebhookHandler(apiConfig)))
		//chirps endpoint
		mux.Handle("GET /api/chirps/{chirpID}", http.HandlerFunc(chirp.HandleGetChirp(apiConfig)))
		mux.Handle("DELETE /api/chirps/{chirpID}", apiConfig.AuthenticateMiddleware(http.HandlerFunc((chirp.HandleDeleteChirp(apiConfig)))))
		mux.Handle("POST /api/chirps", apiConfig.AuthenticateMiddleware(http.HandlerFunc(chirp.HandleCreateChirp(apiConfig))))
		mux.Handle("GET /api/chirps", http.HandlerFunc(chirp.HandleGetChirps(apiConfig)))
		mux.Handle("POST /api/validate_chirp", http.HandlerFunc(chirp.ValidateChirpHandle))
		//auth & user endpoints
		mux.Handle("POST /api/users", http.HandlerFunc(auth.HandleCreateUser(apiConfig)))
		mux.Handle("PUT /api/users", apiConfig.AuthenticateMiddleware(http.HandlerFunc(auth.HandleUpdateUser(apiConfig))))
		mux.Handle("POST /api/login", http.HandlerFunc(auth.HandleUserLogin(apiConfig)))
		mux.Handle("POST /api/refresh", http.HandlerFunc(auth.HandleRefreshToken(apiConfig)))
		mux.Handle("POST /api/revoke", http.HandlerFunc(auth.HandleRevokeToken(apiConfig)))
		mux.Handle("POST /admin/reset", http.HandlerFunc(auth.ResetUsers(apiConfig))) //dangerous (only to be used in dev mode)
		//app endpoints
		mux.Handle("GET /api/healthz", http.HandlerFunc(ReadinessHandler))
		mux.Handle("GET /admin/metrics", http.HandlerFunc(GetHits(apiConfig)))
		mux.Handle("/assets/", http.StripPrefix("/assets", http.FileServer(http.Dir("./assets"))))
		mux.Handle("/app/", http.StripPrefix("/app", apiConfig.MiddlewareMetricsInc(http.FileServer(http.Dir(".")))))
}