package errmsg

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lib/pq"
	"github.com/rs/zerolog/log"
)

func errorPqHandler(errPq *pq.Error) (int, *HttpError) {
	var (
		column    string
		columnMsg string
		costumErr = NewHttpErrors(500, WithMessage("Your request has been failed to process"))
	)

	log.Debug().Msgf("pq error code name: %s", errPq.Code.Name())
	log.Debug().Msgf("pq error detail: %s", errPq.Detail)

	if errPq.Code.Name() == "foreign_key_violation" {
		regex := regexp.MustCompile(`Key \(([^)]+)\)`)
		match := regex.FindStringSubmatch(errPq.Detail)

		if len(match) > 1 {
			column = match[1]
			columnMsg = strings.ReplaceAll(column, "_", " ")
		}

		costumErr.Add(column, "invalid "+columnMsg+".")
	} else if errPq.Code.Name() == "unique_violation" {
		costumErr.SetCode(409)
		regex := regexp.MustCompile(`Key \(([^)]+)\)`)
		match := regex.FindStringSubmatch(errPq.Detail)

		if len(match) > 1 {
			column = match[1]
		}

		if strings.Contains(column, ",") { // checking for unique_violation is compound key
			sliceOfColumns := strings.Split(column, ", ")
			columns := strings.Join(sliceOfColumns, "_and_")
			column = columns
			columnMsg = "combination of " + strings.ReplaceAll(columns, "_", " ")
			costumErr.Add(column, fmt.Sprintf("%s already exists.", columnMsg))
		} else { // unique_violation is not compound key
			columnMsg = strings.ReplaceAll(column, "_", " ")
			msg := fmt.Sprintf("%s already exists.", columnMsg)
			if column == "email" {
				msg = "email already registered."
			}
			costumErr.Add(column, msg)
		}
	} else if errPq.Code.Name() == "not_null_violation" { // null value in column violates not-null constraint
		// pq: null value in column "product_id" of relation "product_inquiries" violates not-null constraint
		regex := regexp.MustCompile(`column \"(.+?)\" of relation \"(.+?)\"`)
		matches := regex.FindStringSubmatch(errPq.Error())
		if len(matches) >= 3 {
			column = matches[1]
			// tableName := matches[2]
			columnNameMsg := strings.ReplaceAll(column, "_", " ")
			costumErr.Add(column, fmt.Sprintf("%s can't be empty.", columnNameMsg))
		}
	}

	return costumErr.Code, costumErr
}
