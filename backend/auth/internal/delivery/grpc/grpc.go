package grpc

import (
	"context"
	"errors"
	auth_pb "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	"google.golang.org/grpc"
	"movies-auth.paarkz/internal/domain/models"
	"movies-auth.paarkz/internal/repository"
	"movies-auth.paarkz/internal/services"
	"movies-auth.paarkz/internal/validator"
	"strings"
)

type serverAPI struct {
	auth_pb.UnimplementedAuthorizationServer
	services *services.Services
}

func Register(gRPCServer *grpc.Server, services *services.Services) {
	auth_pb.RegisterAuthorizationServer(gRPCServer, &serverAPI{services: services})
}

func (s *serverAPI) Check(ctx context.Context, req *auth_pb.CheckRequest) (*auth_pb.CheckResponse, error) {
	authHeader, ok := req.Attributes.Request.Http.Headers["authorization"]
	if !ok {
		return invalidAuthenticationTokenResponse()
	}

	headerParts := strings.Split(authHeader, " ")
	if len(headerParts) != 2 || headerParts[0] != "Bearer" {
		return invalidAuthenticationTokenResponse()
	}

	token := headerParts[1]

	v := validator.New()

	if models.ValidateTokenPlaintext(v, token); !v.Valid() {
		return failedValidationResponse(v.Errors)
	}

	user, err := s.services.UsersService.GetForToken(models.ScopeAuthentication, token)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return invalidAuthenticationTokenResponse()
		}
		return internalServerErrorResponse()
	}

	if !user.Activated {
		return inactiveAccountResponse()
	}

	permissions, err := s.services.PermissionsService.GetAllForUser(user.ID)
	if err != nil {
		return internalServerErrorResponse()
	}

	return successResponse(user.ID, permissions)
}
