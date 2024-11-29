package integration

import (
	"bytes"
	"codebase-app/internal/infrastructure/config"
	"context"
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"
)

var _ ServiceSafeGuard = &safeGuard{}

type ServiceSafeGuard interface {
	IsTextSafe(ctx context.Context, text string) (bool, error)
}

type safeGuard struct {
}

func NewServiceSafeGuard() *safeGuard {
	return &safeGuard{}
}

func (s *safeGuard) IsTextSafe(ctx context.Context, text string) (bool, error) {
	url := config.Envs.Service.SafeGuard.BaseURL + config.Envs.Service.SafeGuard.PredictText

	type bodyResp struct {
		// Text   string `json:"text"`
		IsSafe bool `json:"is_safe"`
	}

	body := map[string]string{
		"text": text,
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::IsTextSafe - Failed to marshal body")
		return false, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::IsTextSafe - Failed to create request")
		return false, err
	}

	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+config.Envs.Service.SafeGuard.Token)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::IsTextSafe - Failed to send request")
		return false, err
	}

	if resp.StatusCode != http.StatusOK {
		log.Error().Int("status_code", resp.StatusCode).Msg("ServiceSafeGuard::IsTextSafe - Invalid status code")
		var respBody map[string]interface{}
		// get error message
		err = json.NewDecoder(resp.Body).Decode(&respBody)
		if err != nil {
			log.Error().Err(err).Msg("ServiceSafeGuard::IsTextSafe - Failed to decode response body")
			return false, err
		}
		log.Error().Any("response", respBody).Msg("ServiceSafeGuard::IsTextSafe - Response body")

		return false, nil
	}

	var respBody bodyResp

	err = json.NewDecoder(resp.Body).Decode(&respBody)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::IsTextSafe - Failed to decode response body")
		return false, err
	}

	return respBody.IsSafe, nil
}
