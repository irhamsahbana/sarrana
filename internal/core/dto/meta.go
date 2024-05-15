package dto

type Meta struct {
	Page      int   `db:"page" json:"page"`
	Paginate  int   `db:"paginate" json:"paginate"`
	TotalData int64 `db:"total_data" json:"total_data"`
	TotalPage int   `db:"total_page" json:"total_page"`
}

// CountTotalPage is a method to count total page
// based on Meta.Paginate and Meta.TotalData
func (m *Meta) CountTotalPage() int {
	if m.Paginate == 0 {
		m.Paginate = 1
	}

	totalPage := int(m.TotalData) / m.Paginate
	if int(m.TotalData)%m.Paginate != 0 {
		totalPage++
	}

	return totalPage
}

type TotalData struct {
	TotalData int64 `db:"total_data" json:"total_data"`
}

func TotalPage(totalData int64, paginate int) int {
	totalPage := int(totalData) / paginate
	if int(totalData)%paginate != 0 {
		totalPage++
	}

	return totalPage
}
