package grpc

import (
	"context"

	"github.com/Ablyamitov/notification-service/internal/mapper"
	"github.com/Ablyamitov/notification-service/internal/service"
	npb "github.com/Ablyamitov/protobuf-notification/proto"
	"google.golang.org/grpc"
)

type NotificationGRPCHandler struct {
	npb.UnimplementedNotificationServiceServer
	emailService *service.EmailService
}

func NewEventGRPCHandler(emailService *service.EmailService) *NotificationGRPCHandler {
	return &NotificationGRPCHandler{emailService: emailService}
}

func RegisterServices(server *grpc.Server, eventService *service.EmailService) {
	notificationGRPCHandler := NewEventGRPCHandler(eventService)
	npb.RegisterNotificationServiceServer(server, notificationGRPCHandler)
}

func (h *NotificationGRPCHandler) CreateUserProfile(ctx context.Context, req *npb.CreateUserProfileRequest) (*npb.CreateUserProfileResponse, error) {
	if err := h.emailService.CreateUserProfile(int(req.UserChatId)); err != nil {
		return &npb.CreateUserProfileResponse{Ok: false}, mapper.ToGrpcError(err)
	}
	return &npb.CreateUserProfileResponse{Ok: true}, nil
}

func (h *NotificationGRPCHandler) SetUpAuthToken(ctx context.Context, req *npb.SetUpAuthTokenRequest) (*npb.SetUpAuthTokenResponse, error) {
	token, err := h.emailService.SetUpAuthToken(req.UserChatId)
	if err != nil {
		return nil, mapper.ToGrpcError(err)
	}
	return mapper.ToProtoSetUpAuthTokenResponse(token), nil
}

func (h *NotificationGRPCHandler) ValidateAuthToken(ctx context.Context, req *npb.ValidateAuthTokenRequest) (*npb.ValidateAuthTokenResponse, error) {
	if err := h.emailService.ValidateAuthToken(req.UserChatId, req.Token); err != nil {
		return &npb.ValidateAuthTokenResponse{Ok: false}, mapper.ToGrpcError(err)
	}
	return &npb.ValidateAuthTokenResponse{Ok: true}, nil

}

func (h *NotificationGRPCHandler) ConfirmEmail(ctx context.Context, req *npb.ConfirmEmailRequest) (*npb.ConfirmEmailResponse, error) {
	if err := h.emailService.ConfirmEmail(req.Token); err != nil {
		return &npb.ConfirmEmailResponse{Ok: false}, mapper.ToGrpcError(err)
	}
	return &npb.ConfirmEmailResponse{Ok: true}, nil

}

func (h *NotificationGRPCHandler) UpdateReceiveEmail(ctx context.Context, req *npb.UpdateReceiveEmailRequest) (*npb.UpdateReceiveEmailResponse, error) {

	receiveEmail, err := h.emailService.UpdateUserProfileReceiveEmail(int(req.UserChatId))
	if err != nil {
		return nil, mapper.ToGrpcError(err)
	}
	return mapper.ToUpdateReceiveEmailResponse(receiveEmail), nil
}

func (h *NotificationGRPCHandler) ProcessEmail(ctx context.Context, req *npb.ProcessEmailRequest) (*npb.ProcessEmailResponse, error) {

	if err := h.emailService.ProcessEmail(req.Email, req.SmtpPassword, req.UserChatId); err != nil {
		return nil, mapper.ToGrpcError(err)
	}
	return &npb.ProcessEmailResponse{Message: "Для подтверждения, перейдите, пожалуйста, по ссылке, которая была отправлена на вашу почту."}, nil
}

func (h *NotificationGRPCHandler) SendCode(ctx context.Context, req *npb.SendCodeRequest) (*npb.SendCodeResponse, error) {

	if err := h.emailService.SendCode(req.Email); err != nil {
		return nil, mapper.ToGrpcError(err)
	}
	return &npb.SendCodeResponse{Success: true}, nil
}

func (h *NotificationGRPCHandler) VerifyCode(ctx context.Context, req *npb.VerifyCodeRequest) (*npb.VerifyCodeResponse, error) {
	if err := h.emailService.VerifyCode(req.Email, req.Code); err != nil {
		return nil, mapper.ToGrpcError(err)
	}
	return &npb.VerifyCodeResponse{Success: true}, nil
}
