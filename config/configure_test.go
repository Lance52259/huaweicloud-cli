package config

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCreateConfiguration(t *testing.T) {
	profileName := "default"
	configuration := Configuration {
		CurrentProfile: profileName,
		Profiles:      []Profile {
			CreateProfile(profileName),
		},
	}

	config := CreateConfiguration()
	assert.Equal(t, config, configuration)


	deleteConfiguration()
}

func TestGetConfiguration(t *testing.T) {
	config, err := getConfiguration()
	assert.NotNilf(t, err, "error message %s", err)
	assert.Equal(t, config, Configuration{})
}

func TestConfiguration_getProfile(t *testing.T) {
	profileName := "default"

	defaultProfile := Profile {
		ProfileName:     profileName,
	}

	configuration := &Configuration{
		CurrentProfile: profileName,
		Profiles:      []Profile {
			defaultProfile,
		},
	}

	p, bool := configuration.getProfile(profileName)
	assert.Equal(t, bool, true)
	assert.Equal(t, p, defaultProfile)

	p, bool = configuration.getProfile("test")
	assert.Equal(t, bool, false)
	assert.Equal(t, p, Profile{})
}

func getProfileAndParamMap(profileName string, accessKey string, secretKey string) (Profile, map[string]string) {
	paramMap := make(map[string]string)
	paramMap["profile"] = profileName
	paramMap["access-key"] = accessKey
	paramMap["secret-key"] = secretKey

	p := Profile {
		ProfileName:     profileName,
		AuthMode:        "AKSK",
		AccessKeyId:     accessKey,
		SecretAccessKey: secretKey,
		StsToken:        "",
		XAuthToken:      "",
		ExpiresAt:       "",
		Region:          "",
		Project:         "",
		Language:        "",
		OutputFormat:    "json",
		config:          nil,
	}

	p.SetEncryptAccessKeyId(p.AccessKeyId)
	p.SetEncryptSecretAccessKey(p.SecretAccessKey)

	return p, paramMap
}

func getProfileWithParam(profileName string, accessKey string, secretKey string) (Profile, map[string]string) {
	defaultProfile, paramMap := getProfileAndParamMap(profileName, accessKey, secretKey)
	defaultProfile.Region = "cn-north-1"
	defaultProfile.Language = "cn"

	return defaultProfile, paramMap
}

func getConfigurationWithProfile(profileName string, p Profile) Configuration {
	return Configuration {
		CurrentProfile: profileName,
		Profiles:      []Profile {
			p,
		},
	}
}

func TestNormalInit(t *testing.T) {
	profileName := "default"
	accessKey := "1"
	secretKey := "2"
	defaultProfile, paramMap := getProfileWithParam(profileName, accessKey, secretKey)
	configuration := getConfigurationWithProfile(profileName, defaultProfile)


	/* 初始化一个含有default profile的configuration */
	NormalInit(paramMap)

	config, err := getConfiguration()
	assert.Equal(t, err, nil)
	assert.Equal(t, config, configuration)

	p, bool := configuration.getProfile(profileName)
	assert.Equal(t, bool, true)
	assert.Equal(t, p, defaultProfile)


	deleteConfiguration()
}

func TestSet(t *testing.T) {
	profileName := "default"
	accessKey := "1"
	secretKey := "2"
	defaultProfile, paramMap := getProfileWithParam(profileName, accessKey, secretKey)
	configuration := getConfigurationWithProfile(profileName, defaultProfile)

	/* 创建一个含有default profile的configuration */
	err := Set(paramMap)
	assert.Equal(t, err, nil)
	config, err := getConfiguration()
	assert.Equal(t, err, nil)
	assert.Equal(t, config, configuration)


	/* 新增一个test profile */
	profileName = "test"
	testProfile, paramMap := getProfileAndParamMap(profileName, accessKey, secretKey)
	configuration = Configuration {
		CurrentProfile: "test",
		Profiles:      []Profile {
			defaultProfile,
			testProfile,
		},
	}

	err = Set(paramMap)
	assert.Equal(t, err, nil)
	config, err = getConfiguration()
	assert.Equal(t, err, nil)
	assert.Equal(t, config, configuration)


	deleteConfiguration()
}

func TestDelete(t *testing.T) {
	profileName := "default"
	accessKey := "1"
	secretKey := "2"
	defaultProfile, paramMap := getProfileAndParamMap(profileName, accessKey, secretKey)
	defaultProfile.Region = "cn-north-1"
	defaultProfile.Language = "cn"


	/* 创建只有一个default profile的configuration，然后删除default profile,再判断configuration是否删除 */
	err := Set(paramMap)
	assert.Equal(t, err, nil)
	deleteMap := make(map[string]string)
	deleteMap[PROFILE] = profileName
	Delete(deleteMap)
	config, err := getConfiguration()
	assert.NotNilf(t, err, "error message %s", err)
	assert.Equal(t, config, Configuration{})


	/* 创建一个包含default profile的configuration, 然后新增一个test profile, 删除default profile，判断configuration是否存在test profile,并且CurrentProfile修改为test */
	err = Set(paramMap)
	assert.Equal(t, err, nil)
	testProfile, paramMap := getProfileAndParamMap("test", accessKey, secretKey)
	err = Set(paramMap)
	assert.Equal(t, err, nil)
	Delete(deleteMap)
	config, err = getConfiguration()
	assert.Equal(t, err, nil)
	configuration := Configuration {
		CurrentProfile: "test",
		Profiles:      []Profile {
			testProfile,
		},
	}
	assert.Equal(t, config, configuration)

	deleteConfiguration()
}

func TestConfigureInitHelp(t *testing.T) {
	configureInitHelp()
}

func TestPrintVersion(t *testing.T) {
	inputCommandStr := []string{"hcloud", " version"}
	PrintVersion(inputCommandStr)
}

func TestGetCurrentProfile(t *testing.T){
	p :=GetCurrentProfile()
	assert.NotNil(t, p)
}

func TestCheckOldAksk(t *testing.T) {
	paramMap := make(map[string]string)
	var p Profile

    err := checkOldAksk(paramMap, &p)
    assert.Nil(t, err)

    p.AccessKeyId = "z7/vK9Pb5i4WlBjhUERi6qM="
    p.SecretAccessKey = "zK5wtib5NS0nIMKZnSE/Pz0="
    paramMap["access-key"] = "1"
    paramMap["secret-key"] = "2"

	err = checkOldAksk(paramMap, &p)
	assert.Nil(t, err)
}

func TestGetConfigureParamUsage(t *testing.T) {
	params := []string {PROFILE, ACCESS_KEY, SECRET_KEY, PROJECT, REGION, OUTPUT, MODE, STSTOKEN, X_AUTH_TOKEN}
	expect := []string {"profile name", "access key", "secrete key", "project id", "region id", "output format", "authentication mode", STSTOKEN, X_AUTH_TOKEN}
	for index := 0; index < len(params); index++ {
		result := getConfigureParamUsage(params[index])
		assert.Equal(t, expect[index], result)
	}
}

func TestCheckConfigureParam(t *testing.T) {
	paramMap := make(map[string]string)
	operation := "show"
	paramMap["profile"] = "test"

    err := CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    paramMap["region"] = "xxx"
    err = CheckConfigureParam(paramMap, operation)
    assert.NotNil(t, err)
}

func TestGetAndPrintDefaultValue(t *testing.T) {
	output := "raw"
	region := "cn-south-1"
	p := Profile{AccessKeyId:"z7/vK9Pb5i4WlBjhUERi6qM=", SecretAccessKey:"zK5wtib5NS0nIMKZnSE/Pz0=", OutputFormat:output, Region:region, Project:"z7/vK9Pb5i4WlBjhUERi6qM="}
	params := []string {ACCESS_KEY, SECRET_KEY, PROJECT, REGION, OUTPUT, "test"}
	expect := []string {"1", "2", "1", region, output, ""}

	for index := 0; index < len(params); index++ {
		result := getAndPrintDefaultValue(p, params[index])
		assert.Equal(t, expect[index], result)
	}
}

func TestGenerateNonce(t *testing.T) {
	assert.NotNil(t, generateNonce())
}