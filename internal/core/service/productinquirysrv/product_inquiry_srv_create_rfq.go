package productinquirysrv

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductInquiryService) CreateRFQ(ctx context.Context, req *dto.RFQrequest) (*dto.RFQResponse, error) {
	var (
		res  = &dto.RFQResponse{}
		user *domain.User
		// token *domain.EmailVerificationToken
	)

	user, _, err := s.authRepo.FindByEmail(ctx, req.Email) // check if user exist
	if err != nil {
		errHttp, ok := err.(*errmsg.HttpError)
		if ok && errHttp.Code == 404 { // if user not found, register user
			password := pkg.GeneratePassword(8)
			registerReq := &dto.RegisterRequest{
				FirstName:            req.FirstName,
				LastName:             req.LastName,
				CompanyName:          req.Company,
				Email:                req.Email,
				Password:             password,
				PasswordConfirmation: password,
				IsCreatedOnRFQ:       true,
			}

			user, _, err = s.authRepo.Register(ctx, registerReq)
			if err != nil {
				log.Error().Err(err).Msg("service::ProductInquiryService-CreateRFQ unable to register user")
				return nil, err
			}

			/*
				note: this is commented out because the function is not needed
			*/
			// err = s.eventRepo.PublishEmailVerification(ctx, user, token)
			// if err != nil {
			// 	log.Error().Err(err).Msg("service::ProductInquiryService-CreateRFQ unable to send email verification")
			// 	return nil, err
			// }
		}

		if !ok {
			log.Error().Err(err).Msg("service::ProductInquiryService-CreateRFQ unable to get user by email")
			return nil, err
		}
	}

	// make inquiry request
	inquiryReq := &dto.ProductInquiryRequest{
		UserId:      user.Id,
		PartNumber:  req.PartNumber,
		Country:     req.Country,
		Quantity:    req.Quantity,
		TargetPrice: req.TargetPrice,
		Phone:       req.Phone,
		Message:     req.Message,
	}

	productInquiry, product, _, err := s.repo.CreateProductInquiry(ctx, inquiryReq)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductInquiryService-CreateRFQ unable to create RFQ")
		return nil, err
	}

	err = s.eventRepo.PublishInquiryNotification(ctx, inquiryReq, user, product, productInquiry)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductInquiryService-CreateRFQ unable to publish inquiry notification")
		return nil, err
	}

	res.SlugProduct = product.SlugProduct
	res.PartNumber = productInquiry.PartNumber
	res.Country = productInquiry.Country
	res.Quantity = productInquiry.Quantity
	res.Phone = productInquiry.Phone
	res.Message = productInquiry.Message

	return res, nil
}
