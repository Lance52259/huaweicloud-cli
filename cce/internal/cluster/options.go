package cluster

import (
	"fmt"
	"regexp"
	"strings"

	cfg "hwcloudcli/cce/command/config"
)

var regionRegexp = regexp.MustCompile(`^[a-z0-9-]+$`)

type Options struct {
	// Required parameters
	AccessKey string
	SecretKey string
	Region    string
	ProjectID string

	// Optional parameters
	SecurityToken string
	CCEEndpoint   string

	// Internal parameters
	TLSVerify bool
}

// Validate validates the configuration options with env fallback, sets defaults, and collects all errors.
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
		errs = append(errs, "project ID is required")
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
