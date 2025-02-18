package storagemanager

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure/config"
	"context"
	"encoding/base64"
	"errors"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

var (
	ErrUnsupportedFileType = errors.New("unsupported or unrecognized file type")
	ErrMaxFileSizeExceeded = errors.New("the base64 string size exceeds the maximum allowed limit")
)

// saveBase64ToFile saves a base64 string to a file with a ULID as the filename.
// The file extension is derived from the detected content type.
func saveBase64ToFile(b64 *string) (filePath string, err error) {
	// Decode the base64 string

	// // check if the base64 string is padded
	// if len(*b64)%4 != 0 {
	// 	padding := strings.Repeat("=", 4-len(*b64)%4)
	// 	*b64 = *b64 + padding
	// }

	data, err := base64.StdEncoding.DecodeString(*b64)
	if err != nil {
		log.Error().Err(err).Msg("failed to decode base64 string")
		return "", err
	}

	// Detect the MIME type of the data
	mimeType := http.DetectContentType(data)

	// Determine the file extension based on the MIME type
	var fileExtension string
	switch mimeType {
	case "image/jpeg":
		fileExtension = ".jpg"
	case "image/png":
		fileExtension = ".png"
	case "image/gif":
		fileExtension = ".gif"
	case "application/pdf":
		fileExtension = ".pdf"
	default:
		return "", ErrUnsupportedFileType
	}

	// Generate a ULID for the file name
	t := time.Now().UTC()
	entropy := ulid.Monotonic(rand.New(rand.NewSource(t.UnixNano())), 0)
	fileName := ulid.MustNew(ulid.Timestamp(t), entropy).String()

	// Create the full file path with the extension
	filePath = fileName + fileExtension

	// Save the file to disk
	err = os.WriteFile(filePath, data, 0644) // 0644 means read-write for owner and read-only for others
	if err != nil {
		log.Error().Err(err).Msg("failed to save file to disk")
		return "", err
	}

	return filePath, nil
}

func CheckBase64SType(b64 *string) (string, error) {
	// Decode the base64 string
	data, err := base64.StdEncoding.DecodeString(*b64)
	if err != nil {
		log.Error().Err(err).Msg("failed to decode base64 string")
		return "", err
	}

	// Detect the MIME type of the data
	mimeType := http.DetectContentType(data)

	return mimeType, nil
}

func IsAllowedMimeType(allowedMimeTypes []string, mimeType string) bool {
	for _, allowedMimeType := range allowedMimeTypes {
		if mimeType == allowedMimeType {
			return true
		}
	}

	return false
}

// CheckBase64Size checks if the base64 string size exceeds the specified limit in KB.
func CheckBase64Size(b64 *string, maxSizeKB int) error {
	// Remove padding characters if present
	*b64 = strings.TrimRight(*b64, "=")

	// Calculate the size in bytes
	sizeInBytes := (len(*b64) * 3) / 4

	// Convert the size to KB
	sizeInKB := sizeInBytes / 1024

	// reassign the base64 string with padding
	*b64 = *b64 + strings.Repeat("=", 4-len(*b64)%4)

	// Check if the size exceeds the maximum allowed size
	if sizeInKB > maxSizeKB {
		return ErrMaxFileSizeExceeded
	}

	return nil
}

func UploadBase64ToDOSpace(
	ctx context.Context,
	dir string, b64 *string,
	maxSizeKB int) (
	filename, url string,
	err error,
) {
	// Check if the base64 string size exceeds the maximum allowed size
	err = CheckBase64Size(b64, maxSizeKB)
	if err != nil {
		return "", "", err
	}

	// Save the base64 string to a file
	filePath, err := saveBase64ToFile(b64)
	if err != nil {
		return "", "", err
	}
	defer removeFile(filePath)

	// var uploader = manager.NewUploader(adapter.Adapters.CrownersStorage)

	filename, err = getFilenameFromPath(filePath)
	if err != nil {
		return "", "", err
	}

	// Open the file
	f, err := os.Open(filePath)
	if err != nil {
		return "", "", err
	}
	defer f.Close()

	key := dir + "/" + filename
	if dir == "" {
		key = filename
	}

	// Upload the file to DigitalOcean Spaces
	result, err := adapter.Adapters.CrownersStorageManager.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(config.Envs.CrownersStorage.Bucket),
		Key:    aws.String(key),
		Body:   f,
		ACL:    types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		return "", "", err
	}

	return key, result.Location, nil
}

func DeleteFileFromDOSpace(ctx context.Context, key string) error {
	// Delete the file from DigitalOcean Spaces
	_, err := adapter.Adapters.CrownersStorage.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(config.Envs.CrownersStorage.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return err
	}

	return nil
}

// RemoveFile deletes the specified file from the file system.
// If the file doesn't exist, it silently succeeds without returning an error.
func removeFile(filePath string) error {
	err := os.Remove(filePath)
	if os.IsNotExist(err) {
		// If the file doesn't exist, return nil to ignore the error
		return nil
	}
	return err
}

func getFilenameFromPath(filePath string) (string, error) {
	// define the separator based on the OS
	separator := string(os.PathSeparator)

	// split the path into parts
	parts := strings.Split(filePath, separator)

	if len(parts) == 0 {
		return "", errors.New("invalid file path")
	}

	// get the last part of the path
	return parts[len(parts)-1], nil
}
