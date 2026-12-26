package api

import (
	"context"
	"encoding/base64"
	"strings"

	"connectrpc.com/connect/v2"
	"github.com/markormesher/atlas/internal/api_gen/atlas/v1/atlasv1connect"
)

var publicProcedures = map[string]struct{}{
	atlasv1connect.AtlasServiceGetPlacesProcedure: {},
}

func (s *apiServer) isAuthorized(authHeader string) bool {
	if authHeader == "" || !strings.HasPrefix(authHeader, "Basic ") {
		l.Warn("no auth header provided")
		return false
	}

	payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(authHeader, "Basic "))
	if err != nil {
		l.Warn("error parsing basic auth header", "error", err)
		return false
	}

	l.Info("comparing '" + string(payload) + "' to stored pw")

	expected := "admin:" + s.core.Config.AdminPassword
	return string(payload) == expected
}

func (s *apiServer) AuthInterceptor() connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			if _, public := publicProcedures[spec.Procedure]; !public {
				callInfo, ok := connect.CallInfoForServerContext(ctx)
				if !ok {
					return connect.NewError(connect.CodeUnauthenticated, "failed to read request authentication details")
				}
				if !s.isAuthorized(callInfo.RequestHeader().Get("authorization")) {
					callInfo.ResponseHeader().Set("Www-Authenticate", `Basic realm="atlas"`)
					return connect.NewError(connect.CodeUnauthenticated, "unauthenticated")
				}
			}

			return next(ctx, spec, stream)
		}
	}
}
