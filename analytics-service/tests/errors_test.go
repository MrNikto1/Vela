package tests

import (
	"testing"

	domainerrors "github.com/vela-platform/analytics-service/internal/domain/errors"
)

func TestDomainError(t *testing.T) {
	err := domainerrors.NewDomainError("ERR_001", "something went wrong")
	if err.Code != "ERR_001" {
		t.Errorf("expected Code ERR_001, got %s", err.Code)
	}
	if err.Message != "something went wrong" {
		t.Errorf("expected Message 'something went wrong', got %s", err.Message)
	}
	if err.Error() != "[ERR_001] something went wrong" {
		t.Errorf("unexpected error string: %s", err.Error())
	}
}

func TestDomainErrorImplementsError(t *testing.T) {
	var err error = domainerrors.NewDomainError("TEST", "msg")
	if err.Error() != "[TEST] msg" {
		t.Errorf("unexpected error string: %s", err.Error())
	}
}

func TestEventNotFoundError(t *testing.T) {
	err := &domainerrors.EventNotFoundError{EventID: "evt-123"}
	if err.Error() != "[ANL_001] event 'evt-123' not found" {
		t.Errorf("unexpected error string: %s", err.Error())
	}
}

func TestEventNotFoundErrorImplementsError(t *testing.T) {
	var err error = &domainerrors.EventNotFoundError{EventID: "evt-xyz"}
	if err.Error() != "[ANL_001] event 'evt-xyz' not found" {
		t.Errorf("unexpected error string: %s", err.Error())
	}
}

func TestReportNotFoundError(t *testing.T) {
	err := &domainerrors.ReportNotFoundError{ReportID: "rep-456"}
	if err.Error() != "[ANL_002] report 'rep-456' not found" {
		t.Errorf("unexpected error string: %s", err.Error())
	}
}

func TestInvalidEventTypeError(t *testing.T) {
	err := &domainerrors.InvalidEventTypeError{Type: "bad.type"}
	if err.Error() != "[ANL_003] invalid event type 'bad.type'" {
		t.Errorf("unexpected error string: %s", err.Error())
	}
}

func TestInvalidDateRangeError(t *testing.T) {
	err := &domainerrors.InvalidDateRangeError{DateFrom: "2024-01-01", DateTo: "2023-12-31"}
	if err.Error() != "[ANL_004] invalid date range: from=2024-01-01 to=2023-12-31" {
		t.Errorf("unexpected error string: %s", err.Error())
	}
}

func TestMetricNotFoundError(t *testing.T) {
	err := &domainerrors.MetricNotFoundError{Date: "2024-01-15", Metric: "DAU"}
	if err.Error() != "[ANL_005] DAU metric for date '2024-01-15' not found" {
		t.Errorf("unexpected error string: %s", err.Error())
	}
}

func TestErrorCodeUniqueness(t *testing.T) {
	codes := map[string]bool{
		(&domainerrors.EventNotFoundError{}).Error():     true,
		(&domainerrors.ReportNotFoundError{}).Error():    true,
		(&domainerrors.InvalidEventTypeError{}).Error():  true,
		(&domainerrors.InvalidDateRangeError{}).Error():  true,
		(&domainerrors.MetricNotFoundError{}).Error():    true,
	}
	expected := map[string]bool{
		"[ANL_001] event '' not found":     true,
		"[ANL_002] report '' not found":    true,
		"[ANL_003] invalid event type ''":  true,
		"[ANL_004] invalid date range: from= to=": true,
		"[ANL_005]  metric for date '' not found": true,
	}
	for code := range codes {
		if !expected[code] {
			t.Errorf("unexpected error code pattern: %s", code)
		}
	}
}
