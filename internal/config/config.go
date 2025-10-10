package config

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"sync/atomic"

	"github.com/Horlarhyinka/chirpy/internal/database"
	"github.com/Horlarhyinka/chirpy/internal/util"
	"github.com/google/uuid"
)
type ContextKey string
type ApiConfig struct {
	FileserverHits atomic.Int32
	Db *database.Queries
	Platform string
	AuthContextKey ContextKey
}

func (conf *ApiConfig) MiddlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conf.FileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (conf *ApiConfig) AuthenticateMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		authToken, err := util.GetBearerToken(r.Header); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
		}
		userId, err := util.VerifyJWT(authToken); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
		}
		userUUID, err := uuid.Parse(userId); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
		}
		user, err := conf.Db.GetUserById(r.Context(), userUUID); if err != nil {
			util.RespondWithError(w, 401, "Authentication failed")
			fmt.Println(err)
			return
		}

		AuthUser := util.User{
			ID: user.ID.String(),
			Email: user.Email,
			CreatedAt: user.CreatedAt.Time.String(),
			UpdatedAt: user.UpdatedAt.Time.String(),
		}
		
		ctx := context.WithValue(r.Context(), conf.AuthContextKey, &AuthUser)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (conf *ApiConfig) GetUserFromRequestCtx(r *http.Request)(*util.User, error){
	userContext, ok := r.Context().Value(conf.AuthContextKey).(*util.User)
	if !ok {
		return &util.User{}, errors.New("user is not authenticated")
	}
	return userContext, nil
}