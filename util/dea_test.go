// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package util

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestString(t *testing.T) {
	assert.Equal(t, "intl", IntlDea.String())
	assert.Equal(t, "gm", GMDea.String())
	assert.Equal(t, "unknown", UnknownDea.String())
}

func TestUnmarshalText(t *testing.T) {
	var d Dea
	tempStation := Station
	Station = cnStation
	err := d.UnmarshalText([]byte("intl"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, IntlDea, d)
	err = d.UnmarshalText([]byte("gm"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, GMDea, d)
	err = d.UnmarshalText([]byte("unknown"))
	EqualError(t, err, GetMessageWithOneParam(MSG_CONFIG_DEA_VALUE_UNSUPPORT_ERROR, CliShortName))

	Station = g42Station
	err = d.UnmarshalText([]byte("unknown"))
	assert.Nil(t, err)
	assert.Equal(t, IntlDea, d)
	Station = tempStation
}

func TestMarshalText(t *testing.T) {
	text, err := IntlDea.MarshalText()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, []byte("intl"), text)
	text, err = GMDea.MarshalText()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, []byte("gm"), text)

	_, err = UnknownDea.MarshalText()
	EqualError(t, err, "not a valid local dea: 0")
}

func TestParseDea(t *testing.T) {
	dea, err := ParseDea("intl")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, IntlDea, dea)
	dea, err = ParseDea("gm")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, GMDea, dea)
	_, err = ParseDea("unknown")
	EqualError(t, err, "not a valid local dea: unknown")
}

func TestGetSupportDea(t *testing.T) {
	assert.Equal(t, []Dea{IntlDea, GMDea}, GetSupportDea())
}

func TestGetDeaList(t *testing.T) {
	assert.Equal(t, []string{"intl", "gm"}, GetDeaList())
}

func TestCreateKeyAndNonceByDea(t *testing.T) {
	key, nonce, err := CreateKeyAndNonceByDea(IntlDea)
	assert.Nil(t, err)
	assert.Equal(t, len(key), len(nonce))
}
