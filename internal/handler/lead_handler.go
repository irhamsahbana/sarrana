package handler

import (
	"codebase-app/internal/core/ports"
)

type LeadHandler struct {
	service ports.LeadService
}

func NewLeadHandler(s ports.LeadService) *LeadHandler {
	return &LeadHandler{s}
}
