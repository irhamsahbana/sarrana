package ports

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/entity"
	"codebase-app/pkg/types/event"
	"context"
)

type UserRepository interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (domain.RegisterResult, error)
	VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) error
	ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) (domain.ResendEmailVerificationResult, error)
	UpdatePhoneVerication(ctx context.Context, req *entity.VerifyPhoneReq) error

	Login(ctx context.Context, req *dto.LoginRequest) (domain.LoginResult, error)
	LoginWithSocial(ctx context.Context, req *dto.LoginSocialRequest) (domain.LoginResult, error)

	ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) (domain.ForgotPasswordResult, error)
	ValidateResetPasswordToken(ctx context.Context, req *dto.ValidateResetPasswordTokenRequest) error
	ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error
	UpdatePassword(ctx context.Context, req *dto.UpdatePasswordRequest) error
	UpdateInterest(ctx context.Context, req *dto.UpdateInterestRequest) error
	UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) error
	UpdateEmail(ctx context.Context, req *dto.UpdateEmailRequest) error
	UpdatePhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error
	UpdateBusinessPhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error
	DeleteBusinessPhoneNumber(ctx context.Context, req *dto.DeletePhoneRequest) error
	UpdateProfilePicture(ctx context.Context, req *dto.UpdateProfilePicRequest) error

	Me(ctx context.Context, req *dto.MeRequest) (domain.MeResult, error)
	UserProfile(ctx context.Context, req *entity.UserProfileRequest) (entity.UserProfileResponse, error)
	GetProfileEvents(ctx context.Context, req *entity.GetProfileEventsRequest) (entity.GetProfileEventsResponse, error)
	GetProfileCommunities(ctx context.Context, req *entity.GetProfileCommunitiesRequest) (entity.GetProfileCommunitiesResponse, error)
	GetProfileCommunityTutors(ctx context.Context, req *entity.GetProfileCommunityTutorsRequest) (entity.GetProfileCommunityTutorsResponse, error)
	GetProfileInterests(ctx context.Context, req *entity.GetProfileInterestsRequest) (entity.GetProfileInterestsResponse, error)

	PublishEmailVerification(ctx context.Context, payload *event.EmailVerificationEventPayload) error
	PublishForgotPassword(ctx context.Context, payload *event.ForgotPasswordEventPayload) error
	DeleteFile(ctx context.Context, req *dto.DeleteFileRequest) error
	UploadFile(ctx context.Context, req *dto.UploadFileRequest) (domain.UploadFileResult, error)
}

type UserService interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (dto.RegisterResponse, error)
	VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) (dto.EmailVerificationResponse, error)
	ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) error
	UpdatePhoneVerication(ctx context.Context, req *entity.VerifyPhoneReq) error

	Login(ctx context.Context, req *dto.LoginRequest) (dto.LoginResponse, error)
	LoginWithSocial(ctx context.Context, req *dto.LoginSocialRequest) (dto.LoginResponse, error)

	ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error
	ValidateResetPasswordToken(ctx context.Context, req *dto.ValidateResetPasswordTokenRequest) error
	ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error
	UpdatePassword(ctx context.Context, req *dto.UpdatePasswordRequest) error
	UpdateInterest(ctx context.Context, req *dto.UpdateInterestRequest) error
	UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) error
	UpdateEmail(ctx context.Context, req *dto.UpdateEmailRequest) error
	UpdatePhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error
	UpdateBusinessPhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error
	DeleteBusinessPhoneNumber(ctx context.Context, req *dto.DeletePhoneRequest) error
	UpdateProfilePicture(ctx context.Context, req *dto.UpdateProfilePicRequest) (dto.UpdateProfilePicResponse, error)

	Me(ctx context.Context, req *dto.MeRequest) (dto.MeResponse, error)
	UserProfile(ctx context.Context, req *entity.UserProfileRequest) (entity.UserProfileResponse, error)
	GetProfileEvents(ctx context.Context, req *entity.GetProfileEventsRequest) (entity.GetProfileEventsResponse, error)
	GetProfileCommunities(ctx context.Context, req *entity.GetProfileCommunitiesRequest) (entity.GetProfileCommunitiesResponse, error)
	GetProfileCommunityTutors(ctx context.Context, req *entity.GetProfileCommunityTutorsRequest) (entity.GetProfileCommunityTutorsResponse, error)
	GetProfileInterests(ctx context.Context, req *entity.GetProfileInterestsRequest) (entity.GetProfileInterestsResponse, error)
}
