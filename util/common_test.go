package util

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGetChineseWordCount(t *testing.T) {

	str1 := "test中国"
	var count int
	count = GetChineseWordCount(str1)
	assert.Equal(t, count, 2)

	str2 := "中国test中国"
	count = GetChineseWordCount(str2)
	assert.Equal(t, count, 4)

	str3 := "中国"
	count = GetChineseWordCount(str3)
	assert.Equal(t, count, 2)

	str4 := "ads"
	count = GetChineseWordCount(str4)
	assert.Equal(t, count, 0)

	str5 := ""
	count = GetChineseWordCount(str5)
	assert.Equal(t, count, 0)

}
