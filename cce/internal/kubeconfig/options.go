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
	AccessKey             []byte
	SecretKey             []byte
	SecurityToken         []byte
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

func (o *Options) Validate() error {
	var errs []string

	if len(o.AccessKey) == 0 {
		o.AccessKey = cfg.GetEnvBytes(cfg.EnvAccessKey)
	}
	if len(o.SecretKey) == 0 {
		o.SecretKey = cfg.GetEnvBytes(cfg.EnvSecretKey)
	}
	if len(o.SecurityToken) == 0 {
		o.SecurityToken = cfg.GetEnvBytes(cfg.EnvSecurityToken)
	}

	if o.ClusterID == "" {
		errs = append(errs, "cluster-id is required")
	}
	if len(o.AccessKey) == 0 {
		errs = append(errs, "ak is required")
	}
	if len(o.SecretKey) == 0 {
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

	if o.CCEEndpoint == "" {
		o.CCEEndpoint = fmt.Sprintf("https://cce.%s.myhuaweicloud.com", o.Region)
	}
	return nil
}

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
