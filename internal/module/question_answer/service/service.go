package service

import (
	"codebase-app/internal/module/question_answer/entity"
	"codebase-app/internal/module/question_answer/ports"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/rs/zerolog/log"
)

var _ ports.QAService = &qaService{}

type qaService struct {
	repo ports.QARepository
}

func NewQAService(repo ports.QARepository) *qaService {
	return &qaService{
		repo: repo,
	}
}

func (s *qaService) CreateQuestion(ctx context.Context, req *entity.CreateQuestionRequest) (entity.CreateQuestionResponse, error) {
	return s.repo.CreateQuestion(ctx, req)
}

func (s *qaService) GetQuestions(ctx context.Context, req *entity.GetQuestionsRequest) (entity.GetQuestionsResponse, error) {
	return s.repo.GetQuestions(ctx, req)
}

func (s *qaService) CreateAnswer(ctx context.Context, req *entity.CreateAnswerRequest) (entity.CreateAnswerResponse, error) {
	isQuestionExist, err := s.repo.IsQuestionExist(ctx, req.QuestionId)
	if err != nil {
		return entity.CreateAnswerResponse{}, err
	}

	if !isQuestionExist {
		log.Warn().Any("payload", req).Msg("service::CreateAnswer - Question not found")
		return entity.CreateAnswerResponse{}, errmsg.NewHttpErrors(404, errmsg.WithMessage("Question not found"))
	}

	return s.repo.CreateAnswer(ctx, req)
}

func (r *qaService) GetQuestionAnswers(ctx context.Context, req *entity.GetQuestionAnswersRequest) (entity.GetQuestionAnswersResponse, error) {
	isQuestion, err := r.repo.IsQuestionExist(ctx, req.QuestionId)
	if err != nil {
		return entity.GetQuestionAnswersResponse{}, err
	}

	if !isQuestion {
		log.Warn().Any("payload", req).Msg("service::GetQuestionAnswers - Question not found")
		return entity.GetQuestionAnswersResponse{}, errmsg.NewHttpErrors(404, errmsg.WithMessage("Question not found"))
	}

	return r.repo.GetQuestionAnswers(ctx, req)
}

func (r *qaService) GetQuestionsAdmin(ctx context.Context, req *entity.GetQuestionsAdminRequest) (entity.GetQuestionsAdminResponse, error) {
	return r.repo.GetQuestionsAdmin(ctx, req)
}

func (r *qaService) GetQuestionAdmin(ctx context.Context, req *entity.GetQuestionAdminRequest) (entity.GetQuestionAdminResponse, error) {
	return r.repo.GetQuestionAdmin(ctx, req)
}

func (r *qaService) GetQuestionAnswersAdmin(ctx context.Context, req *entity.GetQuestionAnswersAdminRequest) (entity.GetQuestionAnswersAdminResponse, error) {
	isQuestion, err := r.repo.IsQuestionExist(ctx, req.QuestionId)
	if err != nil {
		return entity.GetQuestionAnswersAdminResponse{}, err
	}

	if !isQuestion {
		log.Warn().Any("payload", req).Msg("service::GetQuestionAnswersAdmin - Question not found")
		return entity.GetQuestionAnswersAdminResponse{}, errmsg.NewHttpErrors(404, errmsg.WithMessage("Question not found"))
	}

	return r.repo.GetQuestionAnswersAdmin(ctx, req)
}

func (r *qaService) DeleteQuestionAnswer(ctx context.Context, req *entity.DeleteQuestionAnswerRequest) error {
	return r.repo.DeleteQuestionAnswer(ctx, req)
}
