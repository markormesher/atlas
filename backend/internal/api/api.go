package api

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	atlasv1 "github.com/markormesher/atlas/internal/api_gen/atlas/v1"
	"github.com/markormesher/atlas/internal/convert"
	"github.com/markormesher/atlas/internal/core"
	"github.com/markormesher/atlas/internal/logging"
)

var l = logging.Logger

type apiServer struct {
	core *core.Core
}

func NewApiServer(core *core.Core) *apiServer {
	return &apiServer{
		core: core,
	}
}

func (s *apiServer) GetPlaces(ctx context.Context, req *atlasv1.GetPlacesRequest) (*atlasv1.GetPlacesResponse, error) {
	places, err := s.core.GetPlaces(ctx)
	output, err := convert.ConvertSlicePtr(places, err, convertPlaceFromCore)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	return &atlasv1.GetPlacesResponse{
		Places: output,
	}, nil
}

func (s *apiServer) UpdatePlace(ctx context.Context, req *atlasv1.UpdatePlaceRequest) (*atlasv1.UpdatePlaceResponse, error) {
	place, err := convertPlaceToCore(req.Place)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	err = s.core.UpdatePlace(ctx, place)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	return &atlasv1.UpdatePlaceResponse{}, nil
}

func (s *apiServer) DeletePlace(ctx context.Context, req *atlasv1.DeletePlaceRequest) (*atlasv1.DeletePlaceResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	err = s.core.DeletePlace(ctx, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error()).WithCause(err)
	}

	return &atlasv1.DeletePlaceResponse{}, nil
}

func (s *apiServer) AuthCheck(ctx context.Context, req *atlasv1.AuthCheckRequest) (*atlasv1.AuthCheckResponse, error) {
	return &atlasv1.AuthCheckResponse{}, nil
}
