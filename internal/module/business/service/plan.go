package service

import (
	stripeEnt "codebase-app/internal/integration/stripe/entity"
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/shopspring/decimal"
)

func (s *businessService) GetPlans(ctx context.Context) ([]entity.Plan, error) {
	return s.repo.GetPlans(ctx)
}

func (s *businessService) GetPlansDuration(ctx context.Context) ([]entity.PlanDuration, error) {
	return s.repo.GetPlansDuration(ctx)
}

func (s *businessService) BuyPlan(ctx context.Context, req *entity.BuyPlanReq) (entity.BuyPlanResp, error) {
	var resp entity.BuyPlanResp
	result, err := s.repo.BuyPlan(ctx, req)
	if err != nil {
		return resp, err
	}

	// add plan to stripe checkout session
	items := []stripeEnt.Item{
		{
			Productname:        result.Name,
			Qty:                req.Qty,
			ProductPriceInCent: result.Price.Mul(decimal.NewFromInt(100)).IntPart(),
		},
	}

	// add tax if exist
	if result.Tax != nil {
		items = append(items, stripeEnt.Item{
			Productname:        result.Tax.Name,
			Qty:                result.Tax.Qty,
			ProductPriceInCent: result.Tax.Total.Mul(decimal.NewFromInt(100)).IntPart(),
		})
	}

	metadata := map[string]string{
		"payment_id": result.PaymentId,
	}

	session, err := s.stripeInt.CreateCheckoutSession(ctx, result.UserEmail, items, metadata)
	if err != nil {
		return resp, err
	}

	resp.Url = session.URL

	return resp, nil
}
