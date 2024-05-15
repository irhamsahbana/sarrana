package cmd

import (
	"bytes"
	"codebase-app/internal/adapter"
	"codebase-app/internal/repositories/event"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"github.com/xuri/excelize/v2"
)

type excelProductRow struct {
	PartNumber           string
	Manufacturer         string
	Description          string
	AvailableQuantity    int
	MinimalOrderQuantity int
	Price                float64
	Supplier             string
	DateCode             string
	Packaging            string
	Note                 string
	Delete               bool
}

func ExcelProductProcessing(msg jetstream.Msg) {
	var (
		payload = &event.ExcelProductPayload{}
	)

	err := json.Unmarshal(msg.Data(), payload)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while unmarshalling payload")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while rejecting message")
		}
		return
	}

	log.Info().Msgf("excel product processing (excel_file_id: %v, user_id: %v, url: %v)", payload.ExcelFileId, payload.UserId, payload.Url)
	err = processExcelProductFile(payload)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while processing file")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while rejecting message")
		}
		return
	}

	if err := msg.Ack(); err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while rejecting message")
	}
	log.Info().Msg("excel product processing done")
}

func processExcelProductFile(payload *event.ExcelProductPayload) error {
	file, err := getFile(payload.Url)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting file")
		return err
	}

	ctx := context.Background()

	data, err := validateAndConvert(file, payload.ExcelFileId)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while validating data")
		return err
	}

	err = process(ctx, payload, data)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while processing data")
		query := `
		UPDATE
			excel_files
		SET
			status = 'failed',
			updated_at = NOW()
		WHERE
			id =  $1
		`
		_, errDB := adapter.Adapters.VenatronicsPostgres.ExecContext(ctx, query, payload.ExcelFileId)
		if errDB != nil {
			log.Error().Err(errDB).Msg("consumer::ExcelProductProcessing::Error while updating excel file status")
			return errDB
		}
		return err
	}

	return nil
}

func process(ctx context.Context, payload *event.ExcelProductPayload, data []*excelProductRow) error {
	var (
		db = adapter.Adapters.VenatronicsPostgres
	)

	// start a transaction
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while starting transaction")
		return err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while rolling back transaction")
		}
	}()

	for _, row := range data {
		if row.Delete { // delete the product from the database
			query := `
				UPDATE
					products
				SET
					deleted_at = NOW()
				WHERE
					part_number = $1 AND
					manufacturer = $2 AND
					supplier = $3 AND
					date_code = $4
			`
			_, err := tx.ExecContext(ctx, query, row.PartNumber, row.Manufacturer, row.Supplier, row.DateCode)
			if err != nil {
				log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while deleting product")
				return err
			}
		} else { // if the product is not marked for deletion
			// check if the product exists in the database by part number, manufacturer, supplier and date code
			var (
				exists      bool
				productUlid string
			)

			query := `
				SELECT
					ulid
				FROM
					products
				WHERE
					part_number = $1 AND
					manufacturer = $2 AND
					supplier = $3 AND
					date_code = $4
			`
			// ... execute the query and check if the product exists in the database
			err := tx.QueryRowContext(ctx, query, row.PartNumber, row.Manufacturer, row.Supplier, row.DateCode).Scan(&productUlid)
			if err != nil {
				if err != sql.ErrNoRows {
					log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while checking product existence")
					return err
				}
			}

			if productUlid != "" {
				exists = true
			}

			if exists { // update the product in the database
				query := `
					UPDATE
						products
					SET
						description = $1,
						available_quantity = $2,
						minimal_order_quantity = $3,
						price = $4,
						packaging = $5,
						note = $6,
						updated_at = NOW()
					WHERE
						part_number = $7 AND
						manufacturer = $8 AND
						supplier = $9 AND
						date_code = $10
				`
				_, err := tx.ExecContext(ctx, query,
					row.Description,
					row.AvailableQuantity,
					row.MinimalOrderQuantity,
					row.Price,
					row.Packaging,
					row.Note,
					row.PartNumber,
					row.Manufacturer,
					row.Supplier,
					row.DateCode,
				)
				if err != nil {
					log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while updating product")
					return err
				}
			} else {
				// insert the product into the database
				ulid := ulid.Make().String()

				year := time.Now().Year()                        // get month with leading zero
				month := fmt.Sprintf("%02d", time.Now().Month()) // get day with leading zero
				day := fmt.Sprintf("%02d", time.Now().Day())
				timestamp := fmt.Sprintf("%d%s%s", year, month, day)

				slugProduct := "vntrncs-bulk-" + timestamp + "-" + ulid

				slugPartNumber := row.PartNumber
				slugPartNumber = strings.Trim(slugPartNumber, " ")
				slugPartNumber = strings.ReplaceAll(slugPartNumber, "+", "-")
				slugPartNumber = strings.ReplaceAll(slugPartNumber, "&", "-")
				slugPartNumber = strings.ReplaceAll(slugPartNumber, "/", "-")
				slugPartNumber = strings.ReplaceAll(slugPartNumber, "#", "-")

				query := `
					INSERT INTO
						products
					(
						ulid,
						user_id,
						slug_part_number,
						slug_product,
						part_number,
						manufacturer,
						description,
						available_quantity,
						minimal_order_quantity,
						price,
						date_code,
						packaging,
						note
					)
					VALUES
					(
						$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
					)
				`
				_, err := tx.ExecContext(ctx, query,
					ulid,
					payload.UserId,
					slugPartNumber,
					slugProduct,
					row.PartNumber,
					row.Manufacturer,
					row.Description,
					row.AvailableQuantity,
					row.MinimalOrderQuantity,
					row.Price,
					row.DateCode,
					row.Packaging,
					row.Note,
				)

				if err != nil {
					log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while inserting product")
					return err
				}
			}
		}
	}

	// update excel_files table column status completed
	query := `
		UPDATE
			excel_files
		SET
			status = 'completed',
			updated_at = NOW()
		WHERE
			id = $1
	`
	_, err = tx.ExecContext(ctx, query, payload.ExcelFileId)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while updating excel file status")
		return err
	}

	// commit the transaction
	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while committing transaction")
		return err
	}

	return nil
}

func validateAndConvert(file []byte, excelFileId int64) ([]*excelProductRow, error) {
	var (
		data           = make([]*excelProductRow, 0)
		db             = adapter.Adapters.VenatronicsPostgres
		sheetName      string
		err            error
		excelDataError string
	)
	xlsx, err := excelize.OpenReader(bytes.NewReader(file))
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while opening file")
		return nil, err
	}
	defer func() {
		if err := xlsx.Close(); err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while closing file")
		}
	}()

	sheetList := xlsx.GetSheetList()
	if len(sheetList) > 0 {
		sheetName = sheetList[0]
	} else {
		err := errors.New("sheet list is empty")
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting sheet list")
		return nil, err
	}

	rows, err := xlsx.GetRows(sheetName)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting rows")
		return nil, err
	}

	for rowIndex := range rows {
		if rowIndex == 0 { // skip the first row as it is the header row
			continue
		}

		rowNumber := strconv.Itoa(rowIndex + 1)

		partNumber, err := xlsx.GetCellValue(sheetName, "A"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting part number")
			excelDataError += "Error while getting part number on row " + rowNumber + ".\n"
		}
		if partNumber == "" {
			excelDataError += "Part number is empty on row " + rowNumber + ".\n"
		}

		manufacturer, err := xlsx.GetCellValue(sheetName, "B"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting manufacturer")
			excelDataError += "Error while getting manufacturer on row " + rowNumber + ".\n"
		}
		if manufacturer == "" {
			excelDataError += "Manufacturer is empty on row " + rowNumber + ".\n"
		}

		supplier, err := xlsx.GetCellValue(sheetName, "C"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting supplier")
			excelDataError += "Error while getting supplier on row " + rowNumber + ".\n"
		}
		if supplier == "" {
			excelDataError += "Supplier is empty on row " + rowNumber + ".\n"
		}

		description, err := xlsx.GetCellValue(sheetName, "D"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting description")
			excelDataError += "Error while getting description on row " + rowNumber + ".\n"
		}

		availableQuantityString, err := xlsx.GetCellValue(sheetName, "E"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting available quantity")
			excelDataError += "Error while getting available quantity on row " + rowNumber + ".\n"
		}
		availableQuantity, err := strconv.Atoi(availableQuantityString)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while converting available quantity to integer")
			excelDataError += "Error while converting available quantity to integer on row " + rowNumber + ".\n"
		}

		minimalOrderQuantityString, err := xlsx.GetCellValue(sheetName, "F"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting minimal order quantity")
			excelDataError += "Error while getting minimal order quantity on row " + rowNumber + ".\n"
		}
		minimalOrderQuantity, err := strconv.Atoi(minimalOrderQuantityString)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while converting minimal order quantity to integer")
			excelDataError += "Error while converting minimal order quantity to integer on row " + rowNumber + ".\n"
		}

		priceString, err := xlsx.GetCellValue(sheetName, "G"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting price")
			excelDataError += "Error while getting price on row " + rowNumber + ".\n"
		}
		price, err := strconv.ParseFloat(priceString, 64)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while converting price to float")
			excelDataError += "Error while converting price to float on row " + rowNumber + ".\n"
		}

		dateCode, err := xlsx.GetCellValue(sheetName, "H"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting date code")
			excelDataError += "Error while getting date code on row " + rowNumber + ".\n"
		}
		if dateCode == "" {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while converting date code to float")
			excelDataError += "Date code is empty on row " + rowNumber + ".\n"
		}

		packaging, err := xlsx.GetCellValue(sheetName, "I"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting packaging")
			excelDataError += "Error while getting packaging on row " + rowNumber + ".\n"
		}
		if packaging == "" {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while converting packaging to float")
			excelDataError += "Packaging is empty on row " + rowNumber + ".\n"
		}

		note, err := xlsx.GetCellValue(sheetName, "J"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting note")
			excelDataError += "Error while getting note on row " + rowNumber + ".\n"
		}

		deleteString, err := xlsx.GetCellValue(sheetName, "K"+rowNumber)
		if err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while getting delete")
			excelDataError += "Error while getting delete on row " + rowNumber + ".\n"
		}
		delete := false
		if deleteString == "TRUE" {
			delete = true
		}

		data = append(data, &excelProductRow{
			PartNumber:           partNumber,
			Manufacturer:         manufacturer,
			Supplier:             supplier,
			Description:          description,
			AvailableQuantity:    availableQuantity,
			MinimalOrderQuantity: minimalOrderQuantity,
			Price:                price,
			DateCode:             dateCode,
			Packaging:            packaging,
			Note:                 note,
			Delete:               delete,
		})
	}

	if excelDataError != "" {
		err := errors.New(excelDataError)
		query := `
			UPDATE
				excel_files
			SET
				status = 'failed'
			WHERE
				id = $1
		`

		if _, err := db.Exec(query, excelFileId); err != nil {
			log.Error().Err(err).Msg("consumer::ExcelProductProcessing::Error while updating excel file status")
		}

		return nil, err
	} else {
		return data, nil
	}
}

func getFile(url string) ([]byte, error) {
	r, err := http.Get(url)
	if err != nil {
		panic(err)
	}

	defer r.Body.Close()
	return io.ReadAll(r.Body)
}
