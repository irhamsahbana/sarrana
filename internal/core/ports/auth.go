package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
)

type AuthService interface {
	Register(ctx context.Context, req *dto.RegisterRequest) error
	EmailVerification(ctx context.Context, req *dto.EmailVerificationRequest) error
	ResendEmailVerification(ctx context.Context, userId int64) error
	ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error
	ResetPassword(ctx context.Context, token string, password string) error
	ValidatePasswordResetToken(ctx context.Context, token string) error
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
	UserDetail(ctx context.Context, userId int64) (*dto.UserDetailResponse, error)
	UpdatePassword(ctx context.Context, userId int64, req *dto.UpdatePasswordRequest) error
	UpdateProfile(ctx context.Context, userId int64, req *dto.UpdateProfileRequest) error
}

type AuthRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, *domain.Company, error)
	FindById(ctx context.Context, userId int64) (*domain.User, error)
	Register(ctx context.Context, req *dto.RegisterRequest) (user *domain.User, token *domain.EmailVerificationToken, err error)
	ResendEmailVerification(ctx context.Context, userId int64) (user *domain.User, token *domain.EmailVerificationToken, err error)
	SendForgotPassword(ctx context.Context, email string) (user *domain.User, token *domain.PasswordResetToken, err error)
	ResetPassword(ctx context.Context, token string, password string) error
	ValidatePasswordResetToken(ctx context.Context, token string) error
	EmailVerification(ctx context.Context, req *dto.EmailVerificationRequest) error
	UpdatePassword(ctx context.Context, userId int64, newPassword string) error
	UpdateProfile(ctx context.Context, userId int64, isEmailDifferent bool, req *dto.UpdateProfileRequest) error

	UpdateIsCreatedOnRFQ(ctx context.Context, req *dto.RegisterRequest, userId int64, userUlid string) (*domain.EmailVerificationToken, error)
}
