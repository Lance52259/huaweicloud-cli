package kubeconfig

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	cfg "hwcloudcli/cce/command/config"
)

var regionRegexp = regexp.MustCompile(`^[a-z0-9-]+$`)

type Options struct {
	ClusterID             string
	AccessKey             string
	SecretKey             string
	SecurityToken         string
	Region                string
	ProjectID             string
	CCEEndpoint           string
	Output                string
	ContextName           string
	UserName              string
	External              bool
	ExternalTLSVerify     bool
	TLSVerify             bool
	WriteAkSKToKubeconfig bool
}

// Validate validates required fields with env fallback, sets CCEEndpoint default, and collects all errors.
func (o *Options) Validate() error {
	var errs []string

	if o.AccessKey == "" {
		o.AccessKey = cfg.GetEnv(cfg.EnvAccessKey)
	}
	if o.SecretKey == "" {
		o.SecretKey = cfg.GetEnv(cfg.EnvSecretKey)
	}
	if o.SecurityToken == "" {
		o.SecurityToken = cfg.GetEnv(cfg.EnvSecurityToken)
	}

	if o.ClusterID == "" {
		errs = append(errs, "cluster-id is required")
	}
	if o.AccessKey == "" {
		errs = append(errs, "ak is required")
	}
	if o.SecretKey == "" {
		errs = append(errs, "sk is required")
	}
	if o.Region == "" {
		errs = append(errs, "region is required")
	} else if !regionRegexp.MatchString(o.Region) {
		errs = append(errs, "region must contain only lowercase letters, digits, and hyphens")
	}
	if o.ProjectID == "" {
		errs = append(errs, "project-id is required")
	}

	if len(errs) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errs, "; "))
	}

	// Set default CCE endpoint after validation ensures Region is valid
	if o.CCEEndpoint == "" {
		o.CCEEndpoint = fmt.Sprintf("https://cce.%s.myhuaweicloud.com", o.Region)
	}
	return nil
}

// SetDefaults sets default values for output, context name, and user name.
func (o *Options) SetDefaults(cluster *ClusterInfo) {
	if o.Output == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "./"
		}
		o.Output = fmt.Sprintf("%s/.kube/config", home)
	}

	if o.ContextName == "" && cluster != nil {
		o.ContextName = cluster.Name + "-context"
	}

	if o.UserName == "" && cluster != nil {
		o.UserName = cluster.Name + "-user"
	}
}
