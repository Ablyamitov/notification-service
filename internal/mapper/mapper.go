package mapper

import (
	"errors"

	emailerrors "github.com/Ablyamitov/notification-service/internal/errors"

	npb "github.com/Ablyamitov/protobuf-notification/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ToGrpcError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, emailerrors.ServerErr):
		return status.Errorf(codes.Internal, err.Error())
	case errors.Is(err, emailerrors.AlreadyExist):
		return status.Errorf(codes.AlreadyExists, err.Error())
	case errors.Is(err, emailerrors.NotExist):
		return status.Errorf(codes.NotFound, err.Error())
	default:
		return status.Errorf(codes.Internal, err.Error())
	}
}

func ToProtoSetUpAuthTokenResponse(token string) *npb.SetUpAuthTokenResponse {
	return &npb.SetUpAuthTokenResponse{Token: token}
}

func ToUpdateReceiveEmailResponse(receiveEmail bool) *npb.UpdateReceiveEmailResponse {
	return &npb.UpdateReceiveEmailResponse{ReceiveEmail: receiveEmail}
}
