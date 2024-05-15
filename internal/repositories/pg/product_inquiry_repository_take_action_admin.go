package pg

import (
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (r *ProductInquiryRepository) AdminProductInquiryTakeAction(ctx context.Context, req *dto.AdminProductInquiryTakeActionRequest) error {
	var (
		args = make(map[string]interface{})
	)

	args["ulid"] = req.Ulid
	args["action_required"] = req.ActionRequired

	query := `
		UPDATE
			product_inquiries
		SET
			action_taken = :action_required
		WHERE
			ulid = :ulid
	`

	result, err := r.db.NamedExecContext(ctx, query, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductInquiryRepository-AdminProductInquiryTakeAction unable to update product inquiry")
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductInquiryRepository-AdminProductInquiryTakeAction unable to get rows affected")
		return err
	}

	if rowsAffected == 0 {
		return errmsg.NewHttpErrors(http.StatusNotFound, "ulid", "Product inquiry not found.")
	}

	return nil
}
