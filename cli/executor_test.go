package cli

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestPreProcessCommand(t *testing.T) {

	inputCommandStr1 := []string{"hcloud", "--region=XXX", "ecs", "ShowServer", "--server_id=XXXX"}
	preProcessCommand(inputCommandStr1)
	assert.Equal(t, inputCommandStr1, []string{"hcloud", "ecs", "ShowServer", "--region=XXX", "--server_id=XXXX"})

	inputCommandStr2 := []string{"hcloud", "--region=XXX", "--output=XXX", "ecs", "ShowServer", "--server_id=XXXX"}
	preProcessCommand(inputCommandStr2)
	assert.Equal(t, inputCommandStr2, []string{"hcloud", "ecs", "ShowServer", "--region=XXX", "--output=XXX", "--server_id=XXXX"})
}
