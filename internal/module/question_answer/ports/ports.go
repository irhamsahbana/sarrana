package ports

import (
	"codebase-app/internal/module/question_answer/entity"
	"context"
)

type QARepository interface {
	CreateQuestion(ctx context.Context, req *entity.CreateQuestionRequest) (entity.CreateQuestionResponse, error)
	CreateAnswer(ctx context.Context, req *entity.CreateAnswerRequest) (entity.CreateAnswerResponse, error)
	IsQuestionExist(ctx context.Context, questionId string) (bool, error)
	GetQuestions(ctx context.Context, req *entity.GetQuestionsRequest) (entity.GetQuestionsResponse, error)
	GetQuestionAnswers(ctx context.Context, req *entity.GetQuestionAnswersRequest) (entity.GetQuestionAnswersResponse, error)

	// Admin
	GetQuestionsAdmin(ctx context.Context, req *entity.GetQuestionsAdminRequest) (entity.GetQuestionsAdminResponse, error)
	GetQuestionAdmin(ctx context.Context, req *entity.GetQuestionAdminRequest) (entity.GetQuestionAdminResponse, error)
	GetQuestionAnswersAdmin(ctx context.Context, req *entity.GetQuestionAnswersAdminRequest) (entity.GetQuestionAnswersAdminResponse, error)
	DeleteQuestionAnswer(ctx context.Context, req *entity.DeleteQuestionAnswerRequest) error

	QnaAnalytics(ctx context.Context, req *entity.QnaAnalyticsReq) error
}

type QAService interface {
	CreateQuestion(ctx context.Context, req *entity.CreateQuestionRequest) (entity.CreateQuestionResponse, error)
	CreateAnswer(ctx context.Context, req *entity.CreateAnswerRequest) (entity.CreateAnswerResponse, error)
	GetQuestions(ctx context.Context, req *entity.GetQuestionsRequest) (entity.GetQuestionsResponse, error)
	GetQuestionAnswers(ctx context.Context, req *entity.GetQuestionAnswersRequest) (entity.GetQuestionAnswersResponse, error)

	// Admin
	GetQuestionsAdmin(ctx context.Context, req *entity.GetQuestionsAdminRequest) (entity.GetQuestionsAdminResponse, error)
	GetQuestionAdmin(ctx context.Context, req *entity.GetQuestionAdminRequest) (entity.GetQuestionAdminResponse, error)
	GetQuestionAnswersAdmin(ctx context.Context, req *entity.GetQuestionAnswersAdminRequest) (entity.GetQuestionAnswersAdminResponse, error)
	DeleteQuestionAnswer(ctx context.Context, req *entity.DeleteQuestionAnswerRequest) error

	QnaAnalytics(ctx context.Context, req *entity.QnaAnalyticsReq) error
}
