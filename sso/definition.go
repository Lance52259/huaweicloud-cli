// Package sso
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package sso

var (
	identityCenterUrl       = "oidc.%s.myhuaweicloud.com" // IIC服务的region级URL模板,以%s占位,需按用户输入region替换后使用
	identityCenterPortalUrl = ""                           // IIC Portal服务URL地址,用于获取account_id、agency_name、ststoken
	identityCenterRegionUrl string                         // IIC服务最终使用的URL地址,由buildSsoEndpointWithRegion按region替换identityCenterUrl中的%s生成
)
