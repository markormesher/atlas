package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"connectrpc.com/connect/v2"
	"github.com/markormesher/atlas/internal/api_gen/atlas/v1/atlasv1connect"
)

var publicProcedures = map[string]struct{}{
	atlasv1connect.AtlasServiceGetPlacesProcedure: {},
}

const sessionCookieName = "atlas_session"

func (s *apiServer) sessionToken() string {
	hash := sha256.Sum256([]byte(s.core.Config.AdminPassword))
	return hex.EncodeToString(hash[:])
}

func (s *apiServer) isAuthorized(headers *connect.Header) bool {
	req := http.Request{
		Header: http.Header{"Cookie": headers.Values("cookie")},
	}
	cookie, err := req.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}

	return subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(s.sessionToken())) == 1
}

func (s *apiServer) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(s.core.Config.AdminPassword)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    s.sessionToken(),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   30 * 24 * 3600,
	})
	w.WriteHeader(http.StatusOK)
}

func (s *apiServer) AuthInterceptor() connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			if _, public := publicProcedures[spec.Procedure]; !public {
				callInfo, ok := connect.CallInfoForServerContext(ctx)
				if !ok {
					return connect.NewError(connect.CodeUnauthenticated, "failed to read request authentication details")
				}
				if !s.isAuthorized(callInfo.RequestHeader()) {
					return connect.NewError(connect.CodeUnauthenticated, "unauthenticated")
				}
			}

			return next(ctx, spec, stream)
		}
	}
}
