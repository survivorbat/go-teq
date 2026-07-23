# ✅ Gomock Assert

`teq` is a [gomock](https://github.com/uber-go/mock) matcher that uses [testify/assert](https://github.com/stretchr/testify) to perform matches,
providing testify output for use in gomock.

It's short for _Testify Equality_

> ⚠️ This library was originally called go-mockassert, now it's shorter

## ⬇️ Installation

`go get github.com/survivorbat/go-teq`

## 📋 Usage

```go
package main

import (
 "testing"

 "go.uber.org/mock/gomock"
 "github.com/stretchr/testify/require"
 "github.com/survivorbat/go-teq"
)

func TestExample(t *testing.T) {
  t.Parallel()
  // Arrange
  ctrl := gomock.NewController(t)

  testMock := NewMockTestInterface(ctrl)

  expected := &TestType{Name: "foo"}

  // Expect
  testMock.EXPECT().CreateTestType(gomock.Any(), teq.Eq(t, expected))

  // Act
  err := testMock.CreateTestType(t.Context())

  // Assert
  require.NoError(t, err)
}
```

## 🔭 Plans

Not much yet.
