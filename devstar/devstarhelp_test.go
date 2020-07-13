package devstar

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestOptionHelp(t *testing.T) {
    Help()
    assert.True(t, true)
}