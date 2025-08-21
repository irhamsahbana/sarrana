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

func cronListingReminder(db *sqlx.DB) func() {
	log.Info().Msg("Cron job: Listing Reminder")
	return func() {
		log.Info().Msg("Running cron job: Listing Reminder")
		listings, emailData := fetchExpiringListings(db)
		if len(listings) == 0 {
			log.Info().Msg("No listing will expire in 2 days")
			return
		}
		updateExpiringListings(db, listings)
		sendReminderEmails(emailData)
	}
}

func fetchExpiringListings(db *sqlx.DB) ([]string, map[string]listingReminder) {
	var ls []listingReminder
	var listingIds []string
	emailData := make(map[string]listingReminder)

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
		ORDER
			BY u.email
	`

	if err := db.Select(&ls, query); err != nil {
		log.Fatal().Err(err).Msg("Error while querying database")
	}

	for _, l := range ls {
		if _, exists := emailData[l.Email]; !exists {
			emailData[l.Email] = listingReminder{
				Email:      l.Email,
				MemberName: l.MemberName,
			}
		}
		listingIds = append(listingIds, l.Id)
	}

	return listingIds, emailData
}

func updateExpiringListings(db *sqlx.DB, listingIds []string) {
	query := `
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
}

func sendReminderEmails(emailData map[string]listingReminder) {
	mail := config.Envs.Mail
	dialer := gomail.NewDialer(mail.Host, mail.Port, mail.Username, mail.Password)

	for _, data := range emailData {
		log.Info().Any("payload", data.Log()).Msg("Sending email")
		if err := sendEmail(dialer, mail.Username, data); err != nil {
			log.Error().Err(err).Any("payload", data.Log()).Msg("Error while sending email")
		}
	}
}

func sendEmail(dialer *gomail.Dialer, senderEmail string, data listingReminder) error {
	m := gomail.NewMessage()
	m.SetAddressHeader("From", senderEmail, "Crowner Services Platform")
	m.SetHeader("To", data.Email)
	m.SetHeader("Subject", "Reminder: Your Listing is Expiring in 2 Days")

	body, err := constructListingReminderEmailBody(&data)
	if err != nil {
		return err
	}

	m.SetBody("text/html", *body)
	return dialer.DialAndSend(m)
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
