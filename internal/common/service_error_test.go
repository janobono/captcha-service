package common

import (
	"testing"
)

func TestNewServiceError(t *testing.T) {
	err := NewServiceError(0, "TEST_CODE", "Something went wrong")

	if err.Code != "TEST_CODE" {
		t.Errorf("Expected code 'TEST_CODE', got '%s'", err.Code)
	}

	if err.Message != "Something went wrong" {
		t.Errorf("Expected message 'Something went wrong', got '%s'", err.Message)
	}

	expectedErrorString := "(0)[TEST_CODE] Something went wrong"
	if err.Error() != expectedErrorString {
		t.Errorf("Expected Error() to return '%s', got '%s'", expectedErrorString, err.Error())
	}
}
