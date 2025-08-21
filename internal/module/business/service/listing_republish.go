package service

import (
	stripeEnt "codebase-app/internal/integration/stripe/entity"
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"strconv"

	"github.com/shopspring/decimal"
)

func (s *businessService) RepublishListing(ctx context.Context, req *entity.RepublishListingReq) (any, error) {
	result, err := s.repo.IsBusinessVerified(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	if !result.IsVerified {
		return nil, errmsg.NewHttpErrors(403).Message(result.Msg)
	}

	if !req.IsDirect {
		err = s.repo.RepublishListingWithCredits(ctx, req)
		if err != nil {
			return nil, err
		}

		return nil, nil
	} else {
		var resp entity.BuyPlanResp

		result, err := s.repo.RepublishListingDirectly(ctx, req)
		if err != nil {
			return nil, err
		}

		items := []stripeEnt.Item{
			{
				Productname:        result.Name,
				Qty:                1,
				ProductPriceInCent: result.Price.RoundCeil(2).Mul(decimal.NewFromInt(100)).IntPart(),
			},
		}

		for _, booster := range result.Boosters {
			items = append(items, stripeEnt.Item{
				Productname:        booster.Name,
				Qty:                1,
				ProductPriceInCent: booster.Price.RoundCeil(2).Mul(decimal.NewFromInt(100)).IntPart(),
			})
		}

		if result.TaxAmount != nil {
			items = append(items, stripeEnt.Item{
				Productname:        result.TaxAmount.Name,
				Qty:                1,
				ProductPriceInCent: result.TaxAmount.Price,
			})
		}

		metadata := map[string]string{
			"payment_id": result.PaymentId,
			"listing_id": result.ListingId,
			"duration":   strconv.Itoa(int(result.Duration)),
		}

		session, err := s.stripeInt.CreateCheckoutSession(ctx, result.UserEmail, items, metadata)
		if err != nil {
			return nil, err
		}

		resp.Url = session.URL

		return resp, nil
	}
}
