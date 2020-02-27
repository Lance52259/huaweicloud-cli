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

func TestCheckParamFormat(t *testing.T) {

	var param string
	var result bool
	param = "--region=cn-north-1"
	result = checkParamFormat(param)
	assert.Equal(t, result, true)

	param = "--help"
	result = checkParamFormat(param)
	assert.Equal(t, result, true)

	param = "--region="
	result = checkParamFormat(param)
	assert.Equal(t, result, false)

	param = "--region"
	result = checkParamFormat(param)
	assert.Equal(t, result, false)

	param = "region"
	result = checkParamFormat(param)
	assert.Equal(t, result, false)

	param = "--=cn-north-1"
	result = checkParamFormat(param)
	assert.Equal(t, result, false)

	param = "--  ="
	result = checkParamFormat(param)
	assert.Equal(t, result, false)
}

func TestHasDuplicateParam(t *testing.T) {

	params := []string {"--region=XXX", "--project=XXX"}
	err := hasDuplicateParam(params)
	assert.Nil(t, err)

	params = []string {"--region=region1", "--project=project", "--region=region2"}
	err = hasDuplicateParam(params)
	assert.NotNil(t, err)
}
