package integration

import (
	"bytes"
	"codebase-app/internal/infrastructure/config"
	"context"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

var _ ServiceSafeGuard = &safeGuard{}

type ServiceSafeGuard interface {
	IsTextSafe(ctx context.Context, text string) (bool, error)
	IsImageSafe(ctx context.Context, image *string) (bool, error)
}

type safeGuard struct {
}

func NewServiceSafeGuard() *safeGuard {
	return &safeGuard{}
}

func (s *safeGuard) IsTextSafe(ctx context.Context, text string) (bool, error) {
	if !config.Envs.Service.SafeGuard.IsEnable {
		log.Warn().Msg("ServiceSafeGuard::IsTextSafe - SafeGuard service is disabled")
		return true, nil
	}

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
		var respBody any
		// get error message
		err = json.NewDecoder(resp.Body).Decode(&respBody)
		if err != nil {
			log.Error().Err(err).Msg("ServiceSafeGuard::IsTextSafe - Failed to decode response body")
			return false, err
		}
		log.Error().Int("status_code", resp.StatusCode).Any("response", respBody).Msg("ServiceSafeGuard::IsTextSafe - Response body")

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

func (s *safeGuard) IsImageSafe(ctx context.Context, image *string) (bool, error) {
	if !config.Envs.Service.SafeGuard.IsEnable {
		log.Warn().Msg("ServiceSafeGuard::IsImageSafe - SafeGuard service is disabled")
		return true, nil
	}

	url := config.Envs.Service.SafeGuard.BaseURL + config.Envs.Service.SafeGuard.PredictImageFile

	buf, contentType, err := base64ToMultipart(image)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::IsImageSafe - Failed to convert base64 to multipart")
		return false, err
	}

	req, err := http.NewRequest(http.MethodPost, url, buf)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::IsImageSafe - Failed to create request")
		return false, err
	}

	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+config.Envs.Service.SafeGuard.Token)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::IsImageSafe - Failed to send request")
		return false, err
	}

	if resp.StatusCode != http.StatusOK {
		var respBody any
		// get error message
		err = json.NewDecoder(resp.Body).Decode(&respBody)
		if err != nil {
			log.Error().Err(err).Msg("ServiceSafeGuard::IsImageSafe - Failed to decode response body")
			return false, err
		}
		log.Error().Int("status_code", resp.StatusCode).Any("response", respBody).Msg("ServiceSafeGuard::IsImageSafe - Response body")

		return false, nil
	}

	type bodyResp struct {
		IsSafe bool `json:"is_safe"`
	}

	var respBody bodyResp

	err = json.NewDecoder(resp.Body).Decode(&respBody)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::IsImageSafe - Failed to decode response body")
		return false, err
	}

	return respBody.IsSafe, nil
}

func base64ToMultipart(b64 *string) (buf *bytes.Buffer, contentType string, err error) {
	imgData, err := base64.StdEncoding.DecodeString(*b64)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::base64ToMultipart - Failed to decode base64 string")
		return nil, "", err
	}

	mymeType := http.DetectContentType(imgData)
	ext := getExtensionByMimeType(mymeType)

	buf = &bytes.Buffer{}
	writer := multipart.NewWriter(buf)

	formFile, err := writer.CreateFormFile("file", ulid.Make().String()+ext)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::base64ToMultipart - Failed to create form file")
		return nil, "", err
	}

	_, err = formFile.Write(imgData)
	if err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::base64ToMultipart - Failed to write image data")
		return nil, "", err
	}

	if err := writer.Close(); err != nil {
		log.Error().Err(err).Msg("ServiceSafeGuard::base64ToMultipart - Failed to close writer")
		return nil, "", err
	}

	return buf, writer.FormDataContentType(), nil
}

func getExtensionByMimeType(mime string) string {
	switch mime {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	default:
		return ""
	}
}
