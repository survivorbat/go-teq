package teq

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOption_SetsCorrectConfig(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		option   Option
		expected *Config
	}{
		"unexported fields sets assert function": {
			option: ExportedValues(),
			expected: &Config{
				AssertFunc: assert.EqualExportedValues,
			},
		},
		"equal values sets assert function": {
			option: Values(),
			expected: &Config{
				AssertFunc: assert.EqualValues,
			},
		},
	}

	for name, testData := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			actual := new(Config)

			// Act
			testData.option(actual)

			// Assert
			assert.Equal(t, reflect.ValueOf(testData.expected.AssertFunc), reflect.ValueOf(actual.AssertFunc))
		})
	}
}
