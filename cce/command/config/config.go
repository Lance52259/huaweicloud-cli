package config

import "os"

const (
	EnvAccessKey     = "HW_ACCESS_KEY"
	EnvSecretKey     = "HW_SECRET_KEY"
	EnvSecurityToken = "HW_SECURITY_TOKEN"
)

var (
	FeatureBuildExtraCommand     = false
	FeatureWriteAKSKToKubeconfig = false
	FeatureEnableTLSVerify       = false
	envs                         map[string]string
)

// SetEnvs sets the injected environment variables map.
func SetEnvs(envsMap map[string]string) {
	if envsMap == nil {
		envs = nil
		return
	}
	envs = make(map[string]string)
	for k, v := range envsMap {
		envs[k] = v
	}
}

// GetEnv retrieves environment variable from injected envs map, falling back to os.Getenv.
func GetEnv(key string) string {
	if envs != nil {
		if v, ok := envs[key]; ok {
			return v
		}
	}
	return os.Getenv(key)
}
