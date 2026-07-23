package teq

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// Compile-time interface checks
var _ gomock.Matcher = new(Matcher)

// Eq ensures gomock will use testify to verify equality of the actual and the expected call.
func Eq(t *testing.T, expected any, opts ...Option) *Matcher {
	t.Helper()

	cfg := &Config{
		AssertFunc: assert.Equal,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	return &Matcher{T: t, Expected: expected, AssertFunc: cfg.AssertFunc}
}

// Matcher implements gomock.Matcher and uses Expected to assert with actual.
type Matcher struct {
	T          *testing.T
	AssertFunc AssertFunc
	Expected   any
}

// Matches checks whether the expected value matches the actual
func (m *Matcher) Matches(actual any) bool {
	m.T.Helper()
	return m.AssertFunc(m.T, m.Expected, actual)
}

// String returns the type name that the matcher was created for
func (m *Matcher) String() string {
	return fmt.Sprintf("%T", m.Expected)
}
