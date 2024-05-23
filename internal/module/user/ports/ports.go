package ports

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"context"
)

type UserRepository interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (domain.RegisterResult, error)
	Login(ctx context.Context, req *dto.LoginRequest) (domain.LoginResult, error)
	VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) error
	ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) (domain.ResendEmailVerificationResult, error)
	ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) (domain.ForgotPasswordResult, error)
	ValidateResetPasswordToken(ctx context.Context, req *dto.ValidateResetPasswordTokenRequest) error
	ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error
	Me(ctx context.Context, req *dto.MeRequest) (domain.MeResult, error)

	PublishEmailVerification(ctx context.Context, payload *dto.EmailVerificationEventPayload) error
	PublishForgotPassword(ctx context.Context, payload *dto.ForgotPasswordEventPayload) error
}

type UserService interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (dto.RegisterResponse, error)
	Login(ctx context.Context, req *dto.LoginRequest) (dto.LoginResponse, error)
	VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) (dto.EmailVerificationResponse, error)
	ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) error
	ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error
	ValidateResetPasswordToken(ctx context.Context, req *dto.ValidateResetPasswordTokenRequest) error
	ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error
	Me(ctx context.Context, req *dto.MeRequest) (dto.MeResponse, error)
}
