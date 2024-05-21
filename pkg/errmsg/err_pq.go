package errmsg

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lib/pq"
)

func errorPqHandler(errPq *pq.Error) (int, map[string][]string) {
	var (
		errors = make(map[string][]string)
		code   = 500
	)

	if errPq.Code == "23505" && strings.Contains(errPq.Message, "email") {
		errors["email"] = append(errors["email"], "email already registered.")
		code = 409
	} else if strings.Contains(errPq.Message, "violates foreign key constraint") {
		var (
			column    string
			columnMsg string
		)

		regex := regexp.MustCompile(`Key \(([^)]+)\)`)
		match := regex.FindStringSubmatch(errPq.Detail)

		if len(match) > 1 {
			column = match[1]
			columnMsg = strings.ReplaceAll(column, "_", " ")
		}

		errors[column] = append(errors[column], "invalid "+columnMsg+".")
		code = 500
	} else if errPq.Code == "23502" {
		// pq: null value in column "product_id" of relation "product_inquiries" violates not-null constraint
		regex := regexp.MustCompile(`column \"(.+?)\" of relation \"(.+?)\"`)
		matches := regex.FindStringSubmatch(errPq.Error())
		if len(matches) >= 3 {
			columnName := matches[1]
			// tableName := matches[2]
			columnNameMsg := strings.ReplaceAll(columnName, "_", " ")
			errors[columnName] = append(errors[columnName], fmt.Sprintf("%s can't be empty.", columnNameMsg))
		}
	}

	return code, errors
}
