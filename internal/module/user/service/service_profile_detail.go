package service

import (
	"codebase-app/internal/module/user/entity"
	"context"
)

func (s *userService) GetProfileEvents(ctx context.Context, req *entity.GetProfileEventsRequest) (entity.GetProfileEventsResponse, error) {
	return s.repo.GetProfileEvents(ctx, req)
}

func (s *userService) GetProfileCommunities(ctx context.Context, req *entity.GetProfileCommunitiesRequest) (entity.GetProfileCommunitiesResponse, error) {
	return s.repo.GetProfileCommunities(ctx, req)
}

func (s *userService) GetProfileCommunityTutors(ctx context.Context, req *entity.GetProfileCommunityTutorsRequest) (entity.GetProfileCommunityTutorsResponse, error) {
	return s.repo.GetProfileCommunityTutors(ctx, req)
}

func (s *userService) GetProfileInterests(ctx context.Context, req *entity.GetProfileInterestsRequest) (entity.GetProfileInterestsResponse, error) {
	return s.repo.GetProfileInterests(ctx, req)
}
