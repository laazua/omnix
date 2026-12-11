package app

import "omnix/internal/domain"

type (
	ValidationError       = domain.ValidationError
	ImportRowError        = domain.ImportRowError
	ImportValidationError = domain.ImportValidationError
	User                  = domain.User
	Resource              = domain.Resource
	Log                   = domain.Log
	ChangeRow             = domain.ChangeRow
	Ticket                = domain.Ticket
	ActionLog             = domain.ActionLog
	CloudAccount          = domain.CloudAccount
)

var (
	Types          = domain.Types
	Statuses       = domain.Statuses
	Roles          = domain.Roles
	TicketTypes    = domain.TicketTypes
	TicketStatuses = domain.TicketStatuses
	BillingCycles  = domain.BillingCycles
	Required       = domain.Required
	Columns        = domain.Columns
	CloudProviders = domain.CloudProviders
)

func validationError(messages ...string) *domain.ValidationError {
	return domain.NewValidationError(messages...)
}
func now() string                                    { return domain.Now() }
func clean(data map[string]string) map[string]string { return domain.Clean(data) }
func validate(data map[string]string) []string       { return domain.Validate(data) }
func isValidDate(v string) bool                      { return domain.IsValidDate(v) }
func isValidDateTime(v string) bool                  { return domain.IsValidDateTime(v) }
func isValidAmount(v string) bool                    { return domain.IsValidAmount(v) }
func contains(list []string, target string) bool     { return domain.Contains(list, target) }
