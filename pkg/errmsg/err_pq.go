package errmsg

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lib/pq"
	"github.com/rs/zerolog/log"
)

func errorPqHandler(errPq *pq.Error) (int, map[string][]string) {
	var (
		errors = make(map[string][]string)
		code   = 500
	)

	log.Info().Msgf("pq error: %+v", errPq)

	if errPq.Code == "23505" && strings.Contains(errPq.Message, "email") {
		errors["email"] = append(errors["email"], "email already registered.")
		code = 409
	} else if strings.Contains(errPq.Message, "violates foreign key constraint") {
		column := strings.ReplaceAll(errPq.Constraint, "_fkey", "") // remove _fkey from constraint name
		column = strings.ReplaceAll(column, errPq.Table+"_", "")    // remove table name from constraint name

		errors[column] = append(errors[column], "invalid "+column+".")
		code = 500
	} else if errPq.Code == "23502" {
		// pq: null value in column "product_id" of relation "product_inquiries" violates not-null constraint
		regex := regexp.MustCompile(`column \"(.+?)\" of relation \"(.+?)\"`)
		matches := regex.FindStringSubmatch(errPq.Error())
		if len(matches) >= 3 {
			columnName := matches[1]
			// tableName := matches[2]
			errors[columnName] = append(errors[columnName], fmt.Sprintf("%s can't be empty.", columnName))
		}
	}

	return code, errors
}
