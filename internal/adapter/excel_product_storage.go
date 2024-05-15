package adapter

import (
	"codebase-app/internal/infrastructure"
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/rs/zerolog/log"
)

func WithExcelProductStorage() Option {
	return func(a *Adapter) {
		env := infrastructure.Envs.ExcelProductStorage

		a.ExcelProductStorage = s3.New(s3.Options{
			BaseEndpoint: aws.String(env.Endpoint),
			Region:       env.Region,
			Credentials:  aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(env.Key, env.Secret, "")),
		})

		_, err := a.ExcelProductStorage.ListBuckets(context.TODO(), &s3.ListBucketsInput{})
		if err != nil {
			log.Fatal().Err(err).Msgf("Error while connecting to excel product storage: %s", env.Endpoint)
		}

		log.Info().Msg("Excel product storage connected")
	}
}
