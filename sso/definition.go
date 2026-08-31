// Package sso
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package sso

var (
	identityCenterUrl       string // IIC服务的URL地址,来自环境变量
	identityCenterPortalUrl string // IIC Portal服务URL地址,用于获取account_id、agency_name、ststoken
	identityCenterRegionUrl string // IIC服务最终使用的URL地址,用于完成SSO登录,由于为region级服务,需根据用户输入region进行构建
)
