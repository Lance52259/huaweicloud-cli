// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cluster

import (
	"fmt"
	"regexp"
	"strings"

	cfg "hwcloudcli/cce/command/config"
)

var regionRegexp = regexp.MustCompile(`^[a-z0-9-]+$`)

type Options struct {
	AccessKey     []byte
	SecretKey     []byte
	Region        string
	ProjectID     string
	SecurityToken []byte
	CCEEndpoint   string
	TLSVerify     bool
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
		errs = append(errs, "project ID is required")
	}

	if len(errs) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errs, "; "))
	}

	if o.CCEEndpoint == "" {
		o.CCEEndpoint = fmt.Sprintf("https://cce.%s.myhuaweicloud.com", o.Region)
	}
	return nil
}
