package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

var profileParam = meta.InputParams{
	RegionWithCli:     &meta.InputParam{Value: "cn-north-7", HasParsed: true},
	AccessKeyWithCli:  &meta.InputParam{Value: "TestAK", HasParsed: true},
	SecretKeyWithCli:  &meta.InputParam{Value: "TestSKTestSK", HasParsed: true},
	XAuthTokenWithCli: &meta.InputParam{Value: "TestToken", HasParsed: true},
}

func TestGetInputLocalDea(t *testing.T) {
	m := meta.InputParams{}
	d, err := getInputLocalDea(m)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.IntlDea, d)
	m = meta.InputParams{LocalDea: &meta.InputParam{Value: "test", HasParsed: true}}
	_, err = getInputLocalDea(m)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.Bracket(GetCliModeList()))))
	m = meta.InputParams{LocalDea: &meta.InputParam{Value: util.GMDea.String(), HasParsed: true}}
	d, err = getInputLocalDea(m)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.GMDea, d)
	assert.Empty(t, m)
}

func TestChangeDea_IntlToGm(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "intlToGm", profileParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.IntlDea, c.LocalDea)
	assert.Equal(t, len(c.Crypter), len(c.Nonce))
	assert.Len(t, c.Profiles, 1)
	p := c.Profiles[0]
	bytes, err := base64Decode(p.AccessKeyId)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err := util.GetDeaEncryptor(util.IntlDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[AccessKeyWithCli].Value, string(test))
	err = changeDea(c, util.GMDea.String())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.GMDea, c.LocalDea)
	assert.Equal(t, len(c.Nonce), len(c.Crypter)*2)
	assert.Len(t, c.Profiles, 1)
	p = c.Profiles[0]
	bytes, err = base64Decode(p.AccessKeyId)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err = util.GetDeaEncryptor(util.GMDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[AccessKeyWithCli].Value, string(test))
}

func TestChangeDea_GmToIntl(t *testing.T) {
	c, err := CreateConfigurationByDea(util.GMDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "gmToIntl", profileParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.GMDea, c.LocalDea)
	assert.Equal(t, len(c.Nonce), len(c.Crypter)*2)
	assert.Len(t, c.Profiles, 1)
	p := c.Profiles[0]
	bytes, err := base64Decode(p.SecretAccessKey)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err := util.GetDeaEncryptor(util.GMDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[SecretKeyWithCli].Value, string(test))
	err = changeDea(c, util.IntlDea.String())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.IntlDea, c.LocalDea)
	assert.Equal(t, len(c.Crypter), len(c.Nonce))
	assert.Len(t, c.Profiles, 1)
	p = c.Profiles[0]
	bytes, err = base64Decode(p.SecretAccessKey)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err = util.GetDeaEncryptor(util.IntlDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[SecretKeyWithCli].Value, string(test))
}

func TestChangeDea_IntlToIntl(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "intlToIntl", profileParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	var originC *configuration
	originC = c
	assert.Equal(t, util.IntlDea, c.LocalDea)
	assert.Equal(t, len(c.Crypter), len(c.Nonce))
	assert.Len(t, c.Profiles, 1)
	p := c.Profiles[0]
	bytes, err := base64Decode(p.XAuthToken)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test, err := util.GetDeaEncryptor(util.IntlDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, profileParam[XAuthTokenWithCli].Value, string(test))
	err = changeDea(c, util.UnknownDea.String())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.Bracket(GetCliModeList()))))
	err = changeDea(c, util.IntlDea.String())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, len(c.Nonce), len(c.Crypter))
	assert.Equal(t, originC, c)
}

func TestChangeConfigureDea(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, len(c.Crypter), len(c.Nonce))
	err = changeConfigureDea(c, util.GMDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, len(c.Nonce), len(c.Crypter)*2)
}

func TestSetConfigKeyAndNonce_Intl(t *testing.T) {
	p := &Profile{Region: "test"}
	err := SetConfigKeyAndNonce(p, util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, p.config)
	assert.Equal(t, len(p.config.Nonce), len(p.config.Crypter))
	err = p.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte("test"), []byte("test"))
	assert.Nil(t, err)
}

func TestSetConfigKeyAndNonce_Gm(t *testing.T) {
	p := &Profile{Region: "test"}
	err := SetConfigKeyAndNonce(p, util.GMDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, p.config)
	assert.Equal(t, len(p.config.Nonce), len(p.config.Crypter)*2)
	err = p.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte("test"), []byte("test"))
	assert.Nil(t, err)
}
