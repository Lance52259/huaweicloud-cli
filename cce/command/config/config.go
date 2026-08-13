package config

import "os"

var (
	// FeatureBuildExtraCommand whether register extra command under CCE command
	FeatureBuildExtraCommand = false
	// FeatureWriteAKSKToKubeconfig  whether write ak sk to kubeconfig
	FeatureWriteAKSKToKubeconfig = false
	// FeatureEnableTLSVerify whether enable http tls verify
	FeatureEnableTLSVerify = false
	// envs is the injected environment variables map for sensitive parameters.
	envs map[string]string
)

const (
	// EnvAccessKey environment variable for Access Key
	EnvAccessKey = "HW_ACCESS_KEY"
	// EnvSecretKey environment variable for Secret Key
	EnvSecretKey = "HW_SECRET_KEY"
	// EnvSecurityToken environment variable for Security Token
	EnvSecurityToken = "HW_SECURITY_TOKEN"
)

// SetEnvs sets the injected environment variables map.
func SetEnvs(envsMap map[string]string) {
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
