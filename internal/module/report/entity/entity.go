package entity

import "codebase-app/pkg/errmsg"

type ReportReason struct {
	Id    string `json:"id" db:"id"`
	Label string `json:"label" db:"label"`
}

type CreateReportRequest struct {
	UserId string `prop:"user_id" validate:"required"`

	EntityId      string  `json:"entity_id" validate:"required,ulid"`
	EntityType    string  `json:"entity_type" validate:"oneof=crowners question_answers commercials"`
	EntitySubType *string `json:"entity_sub_type"`
	Message       string  `json:"message" validate:"required"`
}

func (r *CreateReportRequest) CustomValidation() error {
	if r.EntityType == "crowners" {
		if r.EntitySubType == nil {
			return errmsg.NewHttpErrors(400).Add("entity_sub_type", "entity sub type is required if entity type is crowners.")
		}

		if *r.EntitySubType != "events" && *r.EntitySubType != "communities" && *r.EntitySubType != "community-tutors" {
			return errmsg.NewHttpErrors(400).Add("entity_sub_type", "entity sub type only can be events, communities, community-tutors.")
		}
	}

	if r.EntityType == "commercials" {
		if r.EntitySubType == nil {
			return errmsg.NewHttpErrors(400).Add("entity_sub_type", "entity sub type is required if entity type is commercials.")
		}

		if *r.EntitySubType != "listings" {
			return errmsg.NewHttpErrors(400).Add("entity_sub_type", "entity sub type only can be listings.")
		}
	}

	return nil
}

type NotifySuperadminRequest struct {
	UserId string `validate:"ulid"`

	Id            string  `json:"id" validate:"ulid"`
	EntityType    string  `json:"entity_type" validate:"oneof=crowners question_answers commercials"`
	EntitySubType *string `json:"entity_sub_type"`
}

func (r *NotifySuperadminRequest) CustomValidation() error {
	if r.EntityType == "crowners" {
		if r.EntitySubType == nil {
			return errmsg.NewHttpErrors(400).Add("entity_sub_type", "entity sub type is required if entity type is crowners.")
		}

		if *r.EntitySubType != "events" && *r.EntitySubType != "communities" && *r.EntitySubType != "community-tutors" {
			return errmsg.NewHttpErrors(400).Add("entity_sub_type", "entity sub type only can be events, communities, community-tutors.")
		}
	}

	if r.EntityType == "commercials" {
		if r.EntitySubType == nil {
			return errmsg.NewHttpErrors(400).Add("entity_sub_type", "entity sub type is required if entity type is commercials.")
		}

		if *r.EntitySubType != "listings" {
			return errmsg.NewHttpErrors(400).Add("entity_sub_type", "entity sub type only can be listings.")
		}
	}
	return nil
}

type NotifySuperadminResult struct {
	Title string
	Body  string
	Link  string
}
