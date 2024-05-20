package adapter

import (
	// "log"

	"codebase-app/internal/infrastructure"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog/log"
)

func WithCrownersPostgres() Option {
	return func(a *Adapter) {
		dbUser := infrastructure.Envs.CrownersPostgres.Username
		dbPassword := infrastructure.Envs.CrownersPostgres.Password
		dbName := infrastructure.Envs.CrownersPostgres.Database
		dbHost := infrastructure.Envs.CrownersPostgres.Host
		dbSSLMode := infrastructure.Envs.CrownersPostgres.SslMode
		dbPort := infrastructure.Envs.CrownersPostgres.Port

		dbMaxPoolSize := infrastructure.Envs.DB.MaxOpenCons
		dbMaxIdleConns := infrastructure.Envs.DB.MaxIdleCons
		dbConnMaxLifetime := infrastructure.Envs.DB.ConnMaxLifetime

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
