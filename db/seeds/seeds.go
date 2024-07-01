package seeds

import (
	"codebase-app/internal/adapter"
	"os"
	"strconv"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/gosimple/slug"
	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

// Seed struct.
type Seed struct {
	db *sqlx.DB
}

// NewSeed return a Seed with a pool of connection to a dabase.
func newSeed(db *sqlx.DB) Seed {
	return Seed{
		db: db,
	}
}

func Execute(db *sqlx.DB, table string, total int) {
	seed := newSeed(db)
	seed.run(table, total)
}

// Run seeds.
func (s *Seed) run(table string, total int) {

	switch table {
	case "slug":
		s.slugSeed()
	case "roles":
		s.rolesSeed()
	case "users":
		s.usersSeed("admin", total)
		s.usersSeed("client", total)
	case "users:admin":
		s.usersSeed("admin", total)
	case "users:client":
		s.usersSeed("client", total)
	case "product_inquiries":
		s.productInquiriesSeed()
	case "all":
		s.rolesSeed()
		s.usersSeed("admin", total)
		s.usersSeed("client", total)
	default:
		log.Info().Msg("No seed to run")
	}

	if table != "" {
		log.Info().Msg("Seed ran successfully")
		log.Info().Msg("Exiting ...")
		if err := adapter.Adapters.Unsync(); err != nil {
			log.Fatal().Err(err).Msg("Error while closing database connection")
		}
		os.Exit(0)
	}
}

func (s *Seed) slugSeed() {
	type dao struct {
		Id    string `db:"id"`
		Title string `db:"title"`
		Slug  string `db:"slug"`
	}

	var (
		data = make([]dao, 0)
	)

	query := `
		SELECT id, title, slug
		FROM crowners
	`

	if err := s.db.Select(&data, query); err != nil {
		log.Error().Err(err).Msg("Error selecting crowners")
	}

	for _, d := range data {
		d.Slug = slug.Make(d.Title)
		query := "UPDATE crowners SET slug = $1 WHERE id = $2"
		_, err := s.db.Exec(query, d.Slug, d.Id)

		if err != nil {
			log.Error().Err(err).Msg("Error updating crowners")
		}
	}
}

// rolesSeed seeds the roles table.
func (s *Seed) rolesSeed() {
	_, err := s.db.Exec(`
		INSERT INTO roles (ulid, name)
		VALUES
			('` + ulid.Make().String() + `', 'admin'),
			('` + ulid.Make().String() + `', 'client')
		`)

	if err != nil {
		log.Error().Err(err).Msg("Error creating roles")
	}

	log.Info().Msg("roles table seeded successfully")
}

// users
func (s *Seed) usersSeed(role string, total int) {
	for i := 0; i < total; i++ {
		order := strconv.Itoa(i + 1)

		tx, err := s.db.Begin()
		if err != nil {
			log.Error().Err(err).Msg("Error starting transaction")
		}
		defer func() {
			if err := tx.Rollback(); err != nil {
				log.Error().Err(err).Msg("Error rolling back transaction")
			}
		}()

		email := "admin@venatronics.com"
		if role == "client" {
			email = "testinguser@venatronics.com"
		}

		_, err = tx.Exec(`
		INSERT INTO users (ulid, role_id, first_name, last_name, email, password, email_verified_at)
		VALUES
			(
				'` + ulid.Make().String() + `',
				(SELECT id FROM roles WHERE name = '` + role + `'),
				'` + gofakeit.FirstName() + `',
				'` + gofakeit.LastName() + `',
				'` + email + `',
				'$2y$10$mVf4BKsfPSh/pjgHjvk.JOlGdkIYgBGyhaU9WQNMWpYskK9MZlb0G',
				NOW()
			)
		`) // password is "password"

		if err != nil {
			log.Error().Err(err).Msg("Error creating users")
		}

		// company for users
		_, err = tx.Exec(`
		INSERT INTO companies (ulid, user_id, name, address, country)
		VALUES
			(
				'` + ulid.Make().String() + `',
				(SELECT id FROM users WHERE email = '` + email + `'),
				'` + gofakeit.Company() + `',
				'` + gofakeit.Street() + `',
				'` + gofakeit.Country() + `'
			)
		`)

		if err != nil {
			log.Error().Err(err).Msg("Error creating companies")
		}

		if err := tx.Commit(); err != nil {
			log.Error().Err(err).Msg("Error committing transaction")
		}

		if err == nil {
			log.Info().Msg("users:" + role + " [" + order + "] seeded successfully")
		}
	}
}

// product inquires
func (s *Seed) productInquiriesSeed() {
	_, err := s.db.Exec(`
		INSERT INTO product_inquiries (ulid, user_id, product_id, quantity, target_price, country, phone, message)
		VALUES
			('` + ulid.Make().String() + `', '2', '286095', '200', '20000', 'Nigeria', '08012345678', 'I want to buy this product'),
			('` + ulid.Make().String() + `', '2', '286106', '3000', '10000', 'Ghana', '08012345678', 'I want to buy this product')
		`)

	if err != nil {
		log.Error().Err(err).Msg("Error creating product inquires")
	}

	log.Info().Msg("product inquires table seeded successfully")
}
