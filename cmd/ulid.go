package cmd

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/region/domain"
	"flag"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func RunULIDGenerator(cmd *flag.FlagSet, args []string) {
	if err := cmd.Parse(args); err != nil {
		log.Fatal().Err(err).Msg("Error while parsing flags")
	}

	adapter.Adapters.Sync(
		adapter.WithCrownersPostgres(),
	)
	defer func() {
		if err := adapter.Adapters.Unsync(); err != nil {
			log.Fatal().Err(err).Msg("Error while closing database connection")
		}
	}()

	db := adapter.Adapters.CrownersPostgres

	// fetch all countries
	log.Info().Msg("Fetching countries")
	countries := make([]domain.Country, 0)
	if err := db.Select(&countries, "SELECT * FROM countries"); err != nil {
		log.Error().Err(err).Msg("Error while fetching countries")
		return
	}

	// make transaction
	log.Info().Msg("Starting transaction")
	tx, err := db.Beginx()
	if err != nil {
		log.Error().Err(err).Msg("Error while starting transaction")
		return
	}
	defer func() {
		log.Info().Msg("Rolling back transaction")
		if err := tx.Rollback(); err != nil {
			log.Error().Err(err).Msg("Error while rolling back transaction")
		}
	}()

	// DONE
	// generate ULID for each country
	// for _, country := range countries {
	// 	log.Info().Msgf("Generating ULID for country %s, with id %v", country.Name, country.OldId)
	// 	ulidId := ulid.Make().String()
	// 	country.Id = &ulidId
	// 	if _, err := tx.Exec(
	// 		"UPDATE countries SET id = $1 WHERE old_id = $2",
	// 		country.Id, country.OldId,
	// 	); err != nil {
	// 		log.Fatal().Err(err).Msg("Error while updating country")
	// 	}
	// }

	// DONE
	// generate ULID for each state
	// log.Info().Msg("Fetching states")
	// states := make([]domain.State, 0)
	// if err := db.Select(&states, "SELECT * FROM states"); err != nil {
	// 	log.Error().Err(err).Msg("Error while fetching states")
	// 	return
	// }

	// for stateI, state := range states {
	// 	log.Info().Msgf("Generating ULID (%v) for state %s, with id %v", stateI, state.Name, state.OldId)
	// 	stateUlid := ulid.Make().String()
	// 	state.Id = &stateUlid

	// 	country := domain.Country{}
	// 	if err := db.Get(&country, "SELECT * FROM countries WHERE old_id = $1", state.OldCountryId); err != nil {
	// 		log.Error().Err(err).Msg("Error while fetching country")
	// 		return
	// 	}

	// 	if _, err := tx.Exec(
	// 		`UPDATE states SET
	// 			id = $1,
	// 			country_id = $2
	// 		WHERE old_id = $3`,
	// 		state.Id, country.Id, state.OldId,
	// 	); err != nil {
	// 		log.Err(err).Msg("Error while updating state")
	// 		return
	// 	}
	// }

	// generate ULID for each city
	log.Info().Msg("Fetching cities")
	cities := make([]domain.City, 0)
	if err := db.Select(&cities, "SELECT * FROM cities WHERE old_country_id = 39"); err != nil {
		log.Error().Err(err).Msg("Error while fetching cities")
		return
	}

	for cityI, city := range cities {
		log.Info().Msgf("Generating ULID (%v) for city %s, with id %v", cityI, city.Name, city.OldId)
		cityUlid := ulid.Make().String()
		city.Id = cityUlid

		state := domain.State{}
		if err := db.Get(&state, "SELECT * FROM states WHERE old_id = $1", city.OldStateId); err != nil {
			log.Error().Err(err).Msg("Error while fetching state")
			return
		}

		if _, err := tx.Exec(
			`UPDATE cities SET
				id = $1,
				state_id = $2,
				country_id = $3
			WHERE
				old_id = $4
			`,
			city.Id, state.Id, state.CountryId, city.OldId,
		); err != nil {
			log.Err(err).Msg("Error while updating city")
			return
		}
	}

	// commit transaction
	log.Info().Msg("Committing transaction")
	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Msg("Error while committing transaction")
	}
}
