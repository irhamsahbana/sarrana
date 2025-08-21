package repository

import (
	"codebase-app/internal/module/message/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *msgRepository) GetDirectMessage(ctx context.Context, req *entity.DirectMessageDetailReq) (entity.DirectMessageDetailResp, error) {
	var (
		query = `
			WITH user_business AS (
				SELECT id FROM businesses WHERE user_id = ?
			)
			SELECT
				dc.id,
				(SELECT id FROM user_business) AS logged_in_business_id,
				CASE
					WHEN dc.first_party_id = (SELECT id FROM user_business) THEN dc.second_party_id
					ELSE dc.first_party_id
				END AS chat_partner_business_id,
				(
					CASE
						WHEN dc.first_party_id = (SELECT id FROM user_business)
							THEN CASE WHEN u2.username IS NOT NULL THEN u2.username ELSE b2.name END
						ELSE CASE WHEN u1.username IS NOT NULL THEN u1.username ELSE b1.name END
					END
				) AS chat_partner_business_name,
				(
					CASE
						WHEN dc.first_party_id = (SELECT id FROM user_business) THEN b2.image_url
						ELSE b1.image_url
					END
				) AS chat_partner_business_image_url
			FROM
				direct_conversations dc
			JOIN
				businesses b1 ON b1.id = dc.first_party_id
			JOIN
				businesses b2 ON b2.id = dc.second_party_id
			JOIN
				users u1 ON u1.id = b1.user_id
			JOIN
				users u2 ON u2.id = b2.user_id
			WHERE
				dc.id = ?
				AND (
					dc.first_party_id = (SELECT id FROM businesses WHERE user_id = ?)
					OR dc.second_party_id = (SELECT id FROM businesses WHERE user_id = ?)
				)
		`
		resp entity.DirectMessageDetailResp
		args = []interface{}{req.UserId, req.ConversationId, req.UserId, req.UserId}
	)

	err := r.db.GetContext(ctx, &resp, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetDirectMessage - Failed to query")
		return resp, err
	}

	return resp, nil
}
