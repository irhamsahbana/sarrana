package integration

import (
	"bytes"
	"codebase-app/internal/infrastructure/config"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

var _ OpenAIModeration = &openAIModeration{}

// Struct untuk request ke OpenAI Moderations API
type ModerationRequest struct {
	Model string           `json:"model"`
	Input []ModerationItem `json:"input"`
}

// Struct untuk masing-masing item dalam input (bisa teks atau gambar)
type ModerationItem struct {
	Type     string      `json:"type"` // Bisa "text" atau "image_url"
	Text     string      `json:"text,omitempty"`
	ImageURL *ImageInput `json:"image_url,omitempty"`
}

// Struct untuk input gambar
type ImageInput struct {
	URL *string `json:"url"`
}

type IsItemSafe struct {
	InputIdx int    `json:"idx"`
	Source   string `json:"source"` // between "text" or "image_url"
	IsSafe   bool   `json:"is_safe"`
}

type OpenAIModeration interface {
	IsTextSafe(ctx context.Context, text string) (bool, error)
	IsImageSafe(ctx context.Context, image *string) (bool, error)
	IsImageURLSafe(ctx context.Context, imageURL *string) (bool, error)
}

type openAIModeration struct {
}

func NewOpenAIModeration() *openAIModeration {
	return &openAIModeration{}
}

func (o *openAIModeration) IsImageSafe(ctx context.Context, image *string) (bool, error) {
	if !config.Envs.Service.OpenAIModeration.IsEnable {
		log.Warn().Msg("openAIModeration::IsImageSafe - SafeGuard service is disabled")
		return true, nil
	}

	if image == nil {
		return false, fmt.Errorf("image is nil")
	}

	img := EnsureBase64WithMime(image)
	if img == nil {
		return false, fmt.Errorf("invalid image")
	}

	items := []ModerationItem{
		{
			Type: "image_url",
			ImageURL: &ImageInput{
				URL: img,
			},
		},
	}

	request := ModerationRequest{
		Model: "omni-moderation-latest",
		Input: items,
	}

	bodyBytes, err := json.Marshal(request)
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsImageSafe - Failed to marshal body")
		return false, err
	}

	url := config.Envs.Service.OpenAIModeration.BaseURL

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsImageSafe - Failed to create request")
		return false, err
	}

	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+config.Envs.Service.OpenAIModeration.APIKey)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsImageSafe - Failed to send request")
		return false, err
	}

	if resp.StatusCode != http.StatusOK {
		var respBody any
		// get error message
		if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
			log.Error().Err(err).Msg("OpenAIModeration::IsImageSafe - Failed to decode response")
			return false, err
		}
		log.Error().Interface("response", respBody).Msg("OpenAIModeration::IsImageSafe - Failed to get response")
		return false, err
	}

	var respBody ModerationResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsImageSafe - Failed to decode response body")
		return false, err
	}

	if len(respBody.Results) == 0 {
		log.Warn().Msg("OpenAIModeration::IsImageSafe - No result found")
		return false, nil
	}

	return !respBody.Results[0].Flagged, nil
}

func (o *openAIModeration) IsImageURLSafe(ctx context.Context, imageURL *string) (bool, error) {
	if !config.Envs.Service.OpenAIModeration.IsEnable {
		log.Warn().Msg("openAIModeration::IsImageURLSafe - SafeGuard service is disabled")
		return true, nil
	}

	if imageURL == nil {
		return false, fmt.Errorf("imageURL is nil")
	}

	items := []ModerationItem{
		{
			Type: "image_url",
			ImageURL: &ImageInput{
				URL: imageURL,
			},
		},
	}

	request := ModerationRequest{
		Model: "omni-moderation-latest",
		Input: items,
	}

	bodyBytes, err := json.Marshal(request)
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsImageURLSafe - Failed to marshal body")
		return false, err
	}

	url := config.Envs.Service.OpenAIModeration.BaseURL

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsImageURLSafe - Failed to create request")
		return false, err
	}

	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+config.Envs.Service.OpenAIModeration.APIKey)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsImageURLSafe - Failed to send request")
		return false, err
	}

	if resp.StatusCode != http.StatusOK {
		var respBody any
		// get error message
		if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
			log.Error().Err(err).Msg("OpenAIModeration::IsImageURLSafe - Failed to decode response")
			return false, err
		}

		log.Error().Interface("response", respBody).Msg("OpenAIModeration::IsImageURLSafe - Failed to get response")
		return false, err
	}

	var respBody ModerationResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsImageURLSafe - Failed to decode response body")
		return false, err
	}

	if len(respBody.Results) == 0 {
		log.Warn().Msg("OpenAIModeration::IsImageURLSafe - No result found")
		return false, nil
	}

	return !respBody.Results[0].Flagged, nil
}

func (o *openAIModeration) IsTextSafe(ctx context.Context, text string) (bool, error) {
	if !config.Envs.Service.OpenAIModeration.IsEnable {
		log.Warn().Msg("openAIModeration::IsTextSafe - SafeGuard service is disabled")
		return true, nil
	}

	items := []ModerationItem{
		{
			Type: "text",
			Text: text,
		},
	}

	bodyBytes, err := json.Marshal(ModerationRequest{
		Model: "omni-moderation-latest",
		Input: items,
	})
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsTextSafe - Failed to marshal body")
		return false, err
	}

	url := config.Envs.Service.OpenAIModeration.BaseURL

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsTextSafe - Failed to create request")
		return false, err
	}

	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+config.Envs.Service.OpenAIModeration.APIKey)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsTextSafe - Failed to send request")
		return false, err
	}

	if resp.StatusCode != http.StatusOK {
		var respBody any
		// get error message
		if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
			log.Error().Err(err).Msg("OpenAIModeration::IsTextSafe - Failed to decode response")
			return false, err
		}
		log.Error().Interface("response", respBody).Msg("OpenAIModeration::IsTextSafe - Failed to get response")
		return false, err
	}

	var respBody ModerationResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		log.Error().Err(err).Msg("OpenAIModeration::IsTextSafe - Failed to decode response body")
		return false, err
	}

	if len(respBody.Results) == 0 {
		log.Warn().Msg("OpenAIModeration::IsTextSafe - No result found")
		return false, nil
	}

	return !respBody.Results[0].Flagged, nil
}

// Struct untuk parsing response OpenAI
type ModerationResponse struct {
	Results []ModerationResult `json:"results"`
}

// Struct untuk hasil analisis
type ModerationResult struct {
	Flagged                   bool                `json:"flagged"`
	CategoryAppliedInputTypes map[string][]string `json:"category_applied_input_types"`
}

// Fungsi untuk mendeteksi format dari base64 image
func DetectImageFormat(base64Data *string) string {
	// Decode base64 untuk mendapatkan header binary
	data, err := base64.StdEncoding.DecodeString(*base64Data)
	if err != nil || len(data) < 4 {
		return "" // Tidak valid atau tidak cukup data
	}

	// Magic numbers untuk beberapa format gambar
	switch {
	case data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF: // JPEG
		return "jpeg"
	case data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47: // PNG
		return "png"
	case data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46: // GIF
		return "gif"
	default:
		return ""
	}
}

// Fungsi untuk memastikan base64 memiliki prefix MIME
func EnsureBase64WithMime(base64Data *string) *string {
	format := DetectImageFormat(base64Data)
	if format == "" {
		return base64Data // Jika tidak bisa dikenali, kirim apa adanya
	}

	// Tambahkan prefix MIME jika belum ada
	prefix := fmt.Sprintf("data:image/%s;base64,", format)
	if !strings.HasPrefix(*base64Data, "data:image/") {
		fullData := prefix + *base64Data
		return &fullData
	}

	return base64Data
}
