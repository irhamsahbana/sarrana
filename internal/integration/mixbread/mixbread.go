package integration

import (
	"bytes"
	"codebase-app/internal/infrastructure/config"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

var _ ServiceMixBread = &mixBread{}

type ServiceMixBread interface {
	CreateEmbeddedData(ctx context.Context, text string) (*string, error)
}

type mixBread struct {
}

func NewServiceMixBread() *mixBread {
	return &mixBread{}
}

type mixBreadRequest struct {
	Model              string `json:"model"`
	Input              string `json:"input"`
	Normalized         bool   `json:"normalized"`
	EncodingFormat     string `json:"encoding_format"`
	TruncationStrategy string `json:"truncation_strategy"`
}

type mixBreadResponse struct {
	Response string `json:"response"`

	Usage struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
	Model          string      `json:"model"`
	Data           []Embedding `json:"data"`
	Object         string      `json:"object"`
	Normalized     bool        `json:"normalized"`
	EncodingFormat string      `json:"encoding_format"`
	Dimensions     int         `json:"dimensions"`
}

type Embedding struct {
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
	Object    string    `json:"object"`
}

func (s *mixBread) CreateEmbeddedData(ctx context.Context, text string) (*string, error) {
	if !config.Envs.Service.MixBread.IsEnable {
		log.Warn().Msg("ServiceMixBread::CreateEmbeddedData - MixBread service is disabled")
		return nil, nil
	}

	url := config.Envs.Service.MixBread.BaseURL

	var bodyRequest = &mixBreadRequest{
		Model:              "mixedbread-ai/mxbai-embed-large-v1",
		Input:              text,
		Normalized:         true,
		EncodingFormat:     "float",
		TruncationStrategy: "end",
	}

	bodyBytes, err := json.Marshal(bodyRequest)
	if err != nil {
		log.Error().Err(err).Msg("ServiceMixBread::CreateEmbeddedData - Failed to marshal body")
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Error().Err(err).Msg("ServiceMixBread::CreateEmbeddedData - Failed to create request")
	}

	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+config.Envs.Service.MixBread.Token)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::CreateEmbeddedData - Failed to send request")
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		var respBody any
		// get error message
		err = json.NewDecoder(resp.Body).Decode(&respBody)
		if err != nil {
			log.Error().Err(err).Msg("ServiceMixBread::CreateEmbeddedData - Failed to decode response body")
			return nil, err
		}
		log.Error().Int("status_code", resp.StatusCode).Any("response", respBody).Msg("ServiceMixBread::Decode - Response body")

		return nil, nil
	}

	var respBody mixBreadResponse

	err = json.NewDecoder(resp.Body).Decode(&respBody)

	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::CreateEmbeddedData - Failed to decode response body")
		return nil, err
	}

	if len(respBody.Data) == 0 {
		log.Error().Err(err).Msg("ServiceSafeGuard::CreateEmbeddedData - no embedded data to save")
		return nil, nil
	}

	vectorData := respBody.Data[0].Embedding
	vectorString := floatSliceToPgVector(vectorData)

	return &vectorString, nil
}

func floatSliceToPgVector(slice []float64) string {
	valuesText := make([]string, len(slice))
	for i, num := range slice {
		valuesText[i] = fmt.Sprintf("%f", num)
	}
	return fmt.Sprintf("[%s]", strings.Join(valuesText, ","))
}
