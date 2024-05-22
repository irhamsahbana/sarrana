package dto

type TagListRequest struct {
}

type TagListResponse struct {
	Id    string         `json:"id"`
	Title string         `json:"title"`
	Child []TagListChild `json:"children"`
}

type TagListChild struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}
