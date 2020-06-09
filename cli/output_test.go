package cli

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestSliceIndex(t *testing.T) {
    fcs := []string{"test", "slice", "index"}
    result := sliceIndex(fcs, "test")
    assert.Equal(t, 0, result)
}
