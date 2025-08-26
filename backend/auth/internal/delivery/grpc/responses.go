package grpc

import (
	"encoding/json"
	"fmt"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	auth_pb "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	envoy_type "github.com/envoyproxy/go-control-plane/envoy/type/v3"
	"github.com/gogo/googleapis/google/rpc"
	rpcstatus "google.golang.org/genproto/googleapis/rpc/status"
	"strings"
)

func invalidAuthenticationTokenResponse() (*auth_pb.CheckResponse, error) {
	return &auth_pb.CheckResponse{
		Status: &rpcstatus.Status{
			Code: int32(rpc.UNAUTHENTICATED),
		},
		HttpResponse: &auth_pb.CheckResponse_DeniedResponse{
			DeniedResponse: &auth_pb.DeniedHttpResponse{
				Status: &envoy_type.HttpStatus{
					Code: envoy_type.StatusCode_Unauthorized,
				},
				Body: "invalid or missing authentication token",
			},
		},
	}, nil
}

func internalServerErrorResponse() (*auth_pb.CheckResponse, error) {
	return &auth_pb.CheckResponse{
		Status: &rpcstatus.Status{
			Code: int32(rpc.UNAUTHENTICATED),
		},
		HttpResponse: &auth_pb.CheckResponse_DeniedResponse{
			DeniedResponse: &auth_pb.DeniedHttpResponse{
				Status: &envoy_type.HttpStatus{
					Code: envoy_type.StatusCode_InternalServerError,
				},
				Body: "the server encountered a problem and could not process your request",
			},
		},
	}, nil
}

func failedValidationResponse(errs map[string]string) (*auth_pb.CheckResponse, error) {
	errsBytes, err := json.Marshal(errs)
	if err != nil {
		return internalServerErrorResponse()
	}

	return &auth_pb.CheckResponse{
		Status: &rpcstatus.Status{
			Code: int32(rpc.UNAUTHENTICATED),
		},
		HttpResponse: &auth_pb.CheckResponse_DeniedResponse{
			DeniedResponse: &auth_pb.DeniedHttpResponse{
				Status: &envoy_type.HttpStatus{
					Code: envoy_type.StatusCode_UnprocessableEntity,
				},
				Body: string(errsBytes),
			},
		},
	}, nil
}

func inactiveAccountResponse() (*auth_pb.CheckResponse, error) {
	return &auth_pb.CheckResponse{
		Status: &rpcstatus.Status{
			Code: int32(rpc.UNAVAILABLE),
		},
		HttpResponse: &auth_pb.CheckResponse_DeniedResponse{
			DeniedResponse: &auth_pb.DeniedHttpResponse{
				Status: &envoy_type.HttpStatus{
					Code: envoy_type.StatusCode_Forbidden,
				},
				Body: "your user account must be activated to access this resource",
			},
		},
	}, nil
}

func successResponse(userID int, permissions []string) (*auth_pb.CheckResponse, error) {
	return &auth_pb.CheckResponse{
		Status: &rpcstatus.Status{
			Code: int32(rpc.OK),
		},
		HttpResponse: &auth_pb.CheckResponse_OkResponse{
			OkResponse: &auth_pb.OkHttpResponse{
				Headers: []*core.HeaderValueOption{
					{
						Header: &core.HeaderValue{
							Key:   "x-user-id",
							Value: fmt.Sprintf("%d", userID),
						},
					},
					{
						Header: &core.HeaderValue{
							Key:   "x-user-permissions",
							Value: strings.Join(permissions, ","),
						},
					},
				},
			},
		},
	}, nil
}
