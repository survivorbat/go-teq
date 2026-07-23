package teq

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type TestType struct {
	Name       string
	occupation string
}

//go:generate mockgen -source ./teq_test.go -typed -package=teq -destination=./mock_test.go
type TestInterface interface {
	CreateTestType(ctx context.Context, input *TestType) error
}

func TestMatcher_WorksInGomock(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    *TestType
		expected *TestType
		options  []Option
	}{
		"default": {
			input: &TestType{
				Name: "abc",
			},
			expected: &TestType{
				Name: "abc",
			},
		},
		"exported values": {
			input: &TestType{
				Name:       "abc",
				occupation: "def",
			},
			expected: &TestType{
				Name:       "abc",
				occupation: "ghi",
			},
			options: []Option{ExportedValues()},
		},
	}

	for name, testData := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			ctrl := gomock.NewController(t)

			testMock := NewMockTestInterface(ctrl)

			// Assert
			testMock.EXPECT().CreateTestType(gomock.Any(), Eq(t, testData.expected, testData.options...))

			// Act
			err := testMock.CreateTestType(t.Context(), testData.input)

			// Assert
			require.NoError(t, err)
		})
	}
}

func TestMatcher_Matches_ReturnsExpectedValue(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputValue    any
		expectedValue any

		expected bool
	}{
		"equals returns true": {
			inputValue:    "ghi",
			expectedValue: "ghi",
			expected:      true,
		},
		"not equals returns false": {
			inputValue:    "ghi",
			expectedValue: 3,
			expected:      false,
		},
	}

	for name, testData := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			mockT := new(testing.T)

			matcher := Eq(mockT, testData.expectedValue)

			// Act
			actual := matcher.Matches(testData.inputValue)

			// Assert
			assert.Equal(t, testData.expected, actual)
		})
	}
}

func TestMatcher_Matches_MatchesOnExportedValues(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputValue    TestType
		expectedValue TestType

		expected bool
	}{
		"equals returns true": {
			inputValue: TestType{
				Name:       "abc",
				occupation: "def",
			},
			expectedValue: TestType{
				Name:       "abc",
				occupation: "ghi",
			},
			expected: true,
		},
		"not equals returns false": {
			inputValue: TestType{
				Name:       "abc",
				occupation: "def",
			},
			expectedValue: TestType{
				Name:       "def",
				occupation: "ghi",
			},
			expected: false,
		},
	}

	for name, testData := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			mockT := new(testing.T)

			matcher := Eq(mockT, testData.expectedValue, ExportedValues())

			// Act
			actual := matcher.Matches(testData.inputValue)

			// Assert
			assert.Equal(t, testData.expected, actual)
		})
	}
}
