package adapter

import (
	// "log"

	"codebase-app/internal/infrastructure/config"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog/log"
)

func WithCrownersPostgres() Option {
	return func(a *Adapter) {
		dbUser := config.Envs.CrownersPostgres.Username
		dbPassword := config.Envs.CrownersPostgres.Password
		dbName := config.Envs.CrownersPostgres.Database
		dbHost := config.Envs.CrownersPostgres.Host
		dbSSLMode := config.Envs.CrownersPostgres.SslMode
		dbPort := config.Envs.CrownersPostgres.Port

		dbMaxPoolSize := config.Envs.DB.MaxOpenCons
		dbMaxIdleConns := config.Envs.DB.MaxIdleCons
		dbConnMaxLifetime := config.Envs.DB.ConnMaxLifetime

		connectionString := "user=" + dbUser + " password=" + dbPassword + " host=" + dbHost + " port=" + dbPort + " dbname=" + dbName + " sslmode=" + dbSSLMode + " TimeZone=UTC"
		db, err := sqlx.Connect("postgres", connectionString)
		if err != nil {
			log.Fatal().Err(err).Msg("Error connecting to Postgres")
		}

		db.SetMaxOpenConns(dbMaxPoolSize)
		db.SetMaxIdleConns(dbMaxIdleConns)
		db.SetConnMaxLifetime(time.Duration(dbConnMaxLifetime) * time.Second)

		// check connection
		err = db.Ping()
		if err != nil {
			log.Fatal().Err(err).Msg("Error connecting to Crowners Postgres")
		}

		a.CrownersPostgres = db
		log.Info().Msg("Crowners Postgres connected")
	}
}
