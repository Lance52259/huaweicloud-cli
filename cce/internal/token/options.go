// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package token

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
	SecurityToken []byte
	ProjectID     string
	ClusterID     string
	STSEndpoint   string
	Region        string
	TokenOnly     bool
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
		errs = append(errs, "project-id is required")
	}
	if o.ClusterID == "" {
		errs = append(errs, "cluster-id is required")
	}

	if len(errs) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errs, "; "))
	}

	if o.STSEndpoint == "" {
		o.STSEndpoint = fmt.Sprintf("https://sts.%s.myhuaweicloud.com", o.Region)
	}
	return nil
}
