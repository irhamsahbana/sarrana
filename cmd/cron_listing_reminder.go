package cmd

import (
	"bytes"
	"codebase-app/internal/infrastructure/config"
	"codebase-app/pkg"
	"html/template"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
	"gopkg.in/gomail.v2"
)

func cronListingReminder(db *sqlx.DB) func() {
	log.Info().Msg("Cron job: Listing Reminder")
	return func() {
		log.Info().Msg("Running cron job: Listing Reminder")
		var ls []listingReminder
		var listingIds []string
		var email = make(map[string]listingReminder)

		query := `
		SELECT
			l.id,
			u.email,
			b.name AS member_name
		FROM
			business_listings l
		JOIN
			businesses b ON l.business_id = b.id
		JOIN
			users u ON b.user_id = u.id
		WHERE
			l.acceptance_status = 'published'
			AND l.end_date BETWEEN NOW() AND NOW() + INTERVAL '48 hours'
			AND l.expiring_monitoring_at IS NULL
		ORDER BY
			u.email
	`

		err := db.Select(&ls, query)
		if err != nil {
			log.Fatal().Err(err).Msg("Error while querying database")
		}

		for _, l := range ls {
			if _, ok := email[l.Email]; !ok {
				email[l.Email] = listingReminder{
					Email:      l.Email,
					MemberName: l.MemberName,
				}
			}

			listingIds = append(listingIds, l.Id)
		}

		if len(listingIds) == 0 {
			log.Info().Msg("No listing will be expired in 2 days")
			return
		}

		query = `
		UPDATE
			business_listings
		SET
			expiring_monitoring_at = NOW()
		WHERE
			id IN (?)
	`

		query, args, err := sqlx.In(query, listingIds)
		if err != nil {
			log.Fatal().Err(err).Msg("Error while building query")
		}

		_, err = db.Exec(db.Rebind(query), args...)
		if err != nil {
			log.Fatal().Err(err).Msg("Error while updating database")
		}

		var (
			mail             = config.Envs.Mail
			mailSmtpHost     = mail.Host
			mailSmtpPort     = mail.Port
			mailSmtpUsername = mail.Username
			mailSmtpPassword = mail.Password
		)

		for _, e := range email {
			log.Info().Any("payload", e.Log()).Msg("Sending email")
			m := gomail.NewMessage()
			m.SetAddressHeader("From", mailSmtpUsername, "Crowner Services Platform")
			m.SetHeader("To", e.Email)
			m.SetHeader("Subject", "Reminder: Your Listing is Expiring in 2 Days")

			body, err := constructListingReminderEmailBody(&e)
			if err != nil {
				log.Error().Err(err).Any("payload", e.Log()).Msg("Error while constructing email body")
				return
			}

			m.SetBody("text/html", *body)

			d := gomail.NewDialer(
				mailSmtpHost,
				mailSmtpPort,
				mailSmtpUsername,
				mailSmtpPassword,
			)
			err = d.DialAndSend(m)
			if err != nil {
				log.Error().Err(err).Any("payload", e.Log()).Msg("Error while sending email")
				return
			}
		}
	}
}

type listingReminder struct {
	Id         string `db:"id"`
	Email      string `db:"email"`
	MemberName string `db:"member_name"`
}

func (r *listingReminder) Log() map[string]interface{} {
	return map[string]interface{}{
		"id":         r.Id,
		"email":      pkg.CensorEmail(r.Email),
		"memberName": r.MemberName,
	}
}

func constructListingReminderEmailBody(payload *listingReminder) (*string, error) {
	tpl, err := template.ParseFiles("templates/email/listing_reminder.html")
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("Error while parsing template")
		return nil, err
	}

	var body bytes.Buffer

	if err := tpl.Execute(&body, payload); err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("Error while executing template")
		return nil, err
	}

	bodyStr := body.String()

	return &bodyStr, nil
}
