package errors

import "fmt"

type DomainError struct {
	Code    string
	Message string
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func NewDomainError(code, message string) *DomainError {
	return &DomainError{Code: code, Message: message}
}

type EventNotFoundError struct {
	EventID string
}

func (e *EventNotFoundError) Error() string {
	return fmt.Sprintf("[ANL_001] event '%s' not found", e.EventID)
}

type ReportNotFoundError struct {
	ReportID string
}

func (e *ReportNotFoundError) Error() string {
	return fmt.Sprintf("[ANL_002] report '%s' not found", e.ReportID)
}

type InvalidEventTypeError struct {
	Type string
}

func (e *InvalidEventTypeError) Error() string {
	return fmt.Sprintf("[ANL_003] invalid event type '%s'", e.Type)
}

type InvalidDateRangeError struct {
	DateFrom string
	DateTo   string
}

func (e *InvalidDateRangeError) Error() string {
	return fmt.Sprintf("[ANL_004] invalid date range: from=%s to=%s", e.DateFrom, e.DateTo)
}

type MetricNotFoundError struct {
	Date   string
	Metric string
}

func (e *MetricNotFoundError) Error() string {
	return fmt.Sprintf("[ANL_005] %s metric for date '%s' not found", e.Metric, e.Date)
}
