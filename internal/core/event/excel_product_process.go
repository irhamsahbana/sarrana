package event

import (
	"codebase-app/internal/adapter"
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
)

type ExcelProductPayload struct {
	ExcelFileId int64  `json:"excel_file_id"`
	UserId      int64  `json:"user_id"`
	Url         string `json:"url"`
}

func PublishExcelProductProcessing(excelFileId, userId int64, url string) error {
	var (
		pub     = adapter.Adapters.ExcelProductPublisher
		payload = ExcelProductPayload{
			ExcelFileId: excelFileId,
			UserId:      userId,
			Url:         url,
		}
	)

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishExcelProductProcessing - Error while marshalling payload")
		return err
	}

	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, SubjectExcelProductProcessing, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishExcelProductProcessing - Error while publishing excel product processing")
		return err
	}

	return nil
}
