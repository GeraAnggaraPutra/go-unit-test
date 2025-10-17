package arithmetic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdd(t *testing.T) {
	// 1. ARRANGE (Set up Inputs and Expectations)
	var (
		a        = 5
		b        = 10
		expected = 15
	)

	// 2. ACT
	actual := Add(a, b)

	// 3. ASSERT (Verify, Expectation vs Actual Result)
	if actual != expected {
		t.Errorf("Add(%d, %d) FAILED. Expected: %d, Got: %d", a, b, expected, actual)
	}

	assert.Equal(t, expected, actual)
}

func TestAddWrong(t *testing.T) {
	// 1. ARRANGE (Set up Inputs and Expectations)
	var (
		a        = 2
		b        = 4
		expected = 8
	)

	// 2. ACT
	actual := Add(a, b) // 6

	// 3. ASSERT (Verify, Expectation vs Actual Result)
	assert.NotEqual(t, expected, actual)
}

func TestAdd2(t *testing.T) {
	t.Run("Positive Numbers", func(t *testing.T) {
		// ARRANGE
		a, b := 3, 7
		expected := 10

		// ACT
		actual := Add(a, b)

		// ASSERT
		assert.Equal(t, expected, actual)
	})

	t.Run("Negative Numbers", func(t *testing.T) {
		// ARRANGE
		a, b := -3, -7
		expected := -10

		// ACT
		actual := Add(a, b)

		// ASSERT
		assert.Equal(t, expected, actual)
	})
}

// Table Driven Test (TDT)
func TestAddTableDriven(t *testing.T) {
	// ARRANGE
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"Positive numbers", 3, 7, 10},
		{"Negative numbers", -3, -7, -10},
		{"Mixed numbers", -3, 7, 4},
		{"Zero", 0, 5, 5},
		{"Both zeros", 0, 0, 0},
	}

	// ACT & ASSERT (Iteration)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := Add(tt.a, tt.b)
			assert.Equal(t, tt.expected, actual)
		})
	}
}
