package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
)

type MemberManagementService interface {
	MemberList(ctx context.Context, req *dto.MemberListRequest) ([]*dto.MemberListResponse, *dto.Meta, error)
	MemberDetail(ctx context.Context, req *dto.MemberDetailRequest) (*dto.MemberDetailResponse, error)
	DeleteMember(ctx context.Context, req *dto.DeleteMemberRequest) error
	CreateMember(ctx context.Context, req *dto.CreateMemberRequest) (*dto.CreateMemberResponse, error)
	UpdateMember(ctx context.Context, req *dto.UpdateMemberRequest) (*dto.UpdateMemberResponse, error)
}

type MemberManagementRepository interface {
	FindMembers(ctx context.Context, req *dto.MemberListRequest) ([]*domain.User, *dto.Meta, error)
	FindMemberDetail(ctx context.Context, req *dto.MemberDetailRequest) (*domain.User, error)
	DeleteMember(ctx context.Context, req *dto.DeleteMemberRequest) error
	CreateMember(ctx context.Context, req *dto.CreateMemberRequest) (*domain.User, error)
	UpdateMember(ctx context.Context, req *dto.UpdateMemberRequest) (*domain.User, error)
}
