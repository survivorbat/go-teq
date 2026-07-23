package teq

import "github.com/stretchr/testify/assert"

// AssertFunc matches the signature of assert.equal and similar functions
type AssertFunc func(assert.TestingT, any, any, ...any) bool

// Config allows customisation for the behaviour of Matcher
type Config struct {
	// AssertFunc can swap assert.Equal with other similar assertions
	AssertFunc AssertFunc
}

// Option are used as input to the New method to customise behaviour
type Option func(*Config)

// ExportedValues sets the assertion function as assert.EqualExportedValues
func ExportedValues() Option {
	return func(c *Config) {
		c.AssertFunc = assert.EqualExportedValues
	}
}

// Values sets the assertion function as assert.EqualValues
func Values() Option {
	return func(c *Config) {
		c.AssertFunc = assert.EqualValues
	}
}
