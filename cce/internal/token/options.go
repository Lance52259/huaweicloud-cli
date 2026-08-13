package token

import (
	"fmt"
	"regexp"
	"strings"

	cfg "hwcloudcli/cce/command/config"
)

var regionRegexp = regexp.MustCompile(`^[a-z0-9-]+$`)

// Options contains all the parameters for token generation
type Options struct {
	AccessKey     string
	SecretKey     string
	SecurityToken string
	ProjectID     string
	ClusterID     string
	STSEndpoint   string
	Region        string
	TokenOnly     bool
}

// Validate checks required fields with env fallback, sets defaults, and collects all errors.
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
	if o.ClusterID == "" {
		errs = append(errs, "cluster-id is required")
	}

	if len(errs) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errs, "; "))
	}

	// Set default STS endpoint after validation ensures Region is valid
	if o.STSEndpoint == "" {
		o.STSEndpoint = fmt.Sprintf("https://sts.%s.myhuaweicloud.com", o.Region)
	}
	return nil
}
