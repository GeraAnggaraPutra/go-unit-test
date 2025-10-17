package conversion

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConvertStringToInteger(t *testing.T) {
	// ARRANGE
	tests := []struct {
		name           string
		input          string
		expectedNumber int
		expectedErr    error // Specific expected error (or nil for success)
		isError        bool  // Flag to check for the presence of ANY error
	}{
		// Success Test Case (No Error)
		{
			name:           "Valid Positive Number",
			input:          "123",
			expectedNumber: 123,
			expectedErr:    nil,
			isError:        false,
		},
		{
			name:           "Another Valid Number",
			input:          "500",
			expectedNumber: 500,
			expectedErr:    nil,
			isError:        false,
		},
		// Failure Test Case (Error Expected)
		{
			name:           "Non-Numeric Input",
			input:          "abc",
			expectedNumber: 0,
			expectedErr:    nil, // We only check for the existence of an error here
			isError:        true,
		},
		{
			name:           "Zero Input",
			input:          "0",
			expectedNumber: 0,
			expectedErr:    errors.New("number must be greater than zero"), // Specific error message check
			isError:        true,
		},
		{
			name:           "Negative Number",
			input:          "-10",
			expectedNumber: -10,
			expectedErr:    errors.New("number must be greater than zero"),
			isError:        true,
		},
	}

	// ACT & ASSERT (Iteration)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// ACT
			actualNum, err := ConvertStringToInteger(tt.input)

			// ASSERT (Conditional Verification)
			if tt.isError {
				//  ASSERT FOR FAILURE CASES
				assert.Error(t, err, "Should have returned an error")

				// Check for a specific error message if defined
				if tt.expectedErr != nil {
					assert.EqualError(t, err, tt.expectedErr.Error(), "Error message mismatch")
				}
			} else {
				//  ASSERT FOR SUCCESS CASES
				assert.Nil(t, err, "Should not have returned an error")
				assert.Equal(t, tt.expectedNumber, actualNum, "Converted number value mismatch")
			}
		})
	}
}
