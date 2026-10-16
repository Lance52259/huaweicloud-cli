# CreateCertificate

创建SSL证书。将监听器和SSL证书绑定后，可以通过负载均衡器实现服务端认证，后端服务器只要提供HTTP服务就能实现安全可靠的连接。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/elb/certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --certificate
    required    string    body    服务端公有密钥证书或者用于认证客户端证书的CA证书，由type字段区分。
    格式：证书为PEM格式。
  --admin_state_up
    optional    boolean    body    SSL证书的管理状态；
    取值范围： true/false。
    该字段为预留字段，暂未启用。只支持设定为true。
  --description
    optional    string    body    SSL证书的描述信息。支持的最大字符长度：255
  --domain
    optional    string    body    服务端证书所签的域名。
    
    取值：总长度为0-1024。
    
    普通域名由若干字符串组成，字符串间以"."分割，单个字符串长度不超过63个字符，只能包含英文字母、数字或"-"，且必须以字母或数字开头和结尾。
    
    泛域名仅允许首段为"*"，其他取值限制与普通域名一致。如：*.domain.com，但不能是：*my.domain.com
    
    该字段仅type为server时有效。
  --enterprise_project_id
    optional    string    body    企业项目ID。
    
    传入all_granted_eps表示查询所有有权限的企业项目资源；"0"表示查询默认企业项目资源；或者指定的企业项目ID下的资源。
  --name
    optional    string    body    SSL证书的名称。支持的最大字符长度：255
  --private_key
    optional    string    body    服务端的私有密钥。
    格式：私钥为PEM格式。
    该字段仅type为server时有效且为必选。
    该字段在type为client时无效。
  --protection_reason
    optional    string    body    参数解释： 设置修改保护的原因 
    约束限制： 仅当protection_status为consoleProtection时有效 
    取值范围： 无 
    默认取值： 空
  --protection_status
    optional    string    body    参数解释： 修改保护状态 
    约束限制： 无 
    取值范围： 
    - nonProtection: 不保护
    - consoleProtection: 控制台修改保护 
    默认取值： nonProtection
  --source
    optional    string    body    参数解释： 证书来源 
    约束限制： 当scm_certificate_id不为空，且未传入source时，默认取值为“scm”。 
    取值范围： 无 
    默认取值： 当scm_certificate_id不为空，且未传入source时，默认取值为“scm”； 其他情况下默认为空。
  --type
    optional    string    body    SSL证书的类型。默认值：server；
    取值范围：
    server：服务端证书；
    client：客户端证书；
```

## 请求示例

1. 执行 `hcloud ELB CreateCertificate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateCertificate/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "admin_state_up": true,
    "certificate": "value",
    "description": "value",
    "domain": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "private_key": "value",
    "protection_reason": "value",
    "protection_status": "value",
    "source": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateCertificate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    SSL证书id
  tenant_id
    string    SSL证书所在的项目ID
  admin_state_up
    boolean    SSL证书的管理状态；暂不支持
  name
    string    SSL证书的名称。
  description
    string    SSL证书的描述。
  type
    string    SSL证书的类型。分为服务器证书(server)和CA证书(client)。
  domain
    string    服务器证书所签域名。该字段仅type为server时有效。
  private_key
    string    服务器证书的私钥。仅type为server时有效。type为server时必选。
  certificate
    string    当type为server时，表示服务器证书的公钥；当type为client时，表示用于认证客户端证书的CA证书。
  expire_time
    string    SSL证书的过期时间。
    UTC时间，格式为：yyyy-MM-dd HH:mm:ss ，如2020-05-28 08:30:09
  create_time
    string    SSL证书的创建时间。
    UTC时间，格式为：yyyy-MM-dd HH:mm:ss ，如2020-05-28 08:30:09
  update_time
    string    SSL证书的更新时间。
    UTC时间，格式为：yyyy-MM-dd HH:mm:ss ，如2020-05-28 08:30:09
  source
    string    参数解释： 证书来源 
    约束限制： 当scm_certificate_id不为空，且未传入source时，默认取值为“scm”。 
    取值范围： 无 
    默认取值： 当scm_certificate_id不为空，且未传入source时，默认取值为“scm”； 其他情况下默认为空。
  protection_status
    string    参数解释： 修改保护状态 
    约束限制： 无 
    取值范围： 
    - nonProtection: 不保护 
    - consoleProtection: 控制台修改保护 
    默认取值： nonProtection
  protection_reason
    string    参数解释： 设置修改保护的原因 约束限制： 仅当protection_status为consoleProtection时有效 取值范围： 无 默认取值： 空
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "certificate": "-----BEGIN CERTIFICATE-----\r\nMIIDpTCCAo2gAwIBAgIJAKdmmOBYnFvoMA0GCSqGSIb3DQEBCwUAMGkxCzAJBgNV\r\nBAYTAnh4MQswCQYDVQQIDAJ4eDELMAkGA1UEBwwCeHgxCzAJBgNVBAoMAnh4MQsw\r\nCQYDVQQLDAJ4eDELMAkGA1UEAwwCeHgxGTAXBgkqhkiG9w0BCQEWCnh4QDE2My5j\r\nb20wHhcNMTcxMjA0MDM0MjQ5WhcNMjAxMjAzMDM0MjQ5WjBpMQswCQYDVQQGEwJ4\r\neDELMAkGA1UECAwCeHgxCzAJBgNVBAcMAnh4MQswCQYDVQQKDAJ4eDELMAkGA1UE\r\nCwwCeHgxCzAJBgNVBAMMAnh4MRkwFwYJKoZIhvcNAQkBFgp4eEAxNjMuY29tMIIB\r\nIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAwZ5UJULAjWr7p6FVwGRQRjFN\r\n2s8tZ/6LC3X82fajpVsYqF1xqEuUDndDXVD09E4u83MS6HO6a3bIVQDp6/klnYld\r\niE6Vp8HH5BSKaCWKVg8lGWg1UM9wZFnlryi14KgmpIFmcu9nA8yV/6MZAe6RSDmb\r\n3iyNBmiZ8aZhGw2pI1YwR+15MVqFFGB+7ExkziROi7L8CFCyCezK2/oOOvQsH1dz\r\nQ8z1JXWdg8/9Zx7Ktvgwu5PQM3cJtSHX6iBPOkMU8Z8TugLlTqQXKZOEgwajwvQ5\r\nmf2DPkVgM08XAgaLJcLigwD513koAdtJd5v+9irw+5LAuO3JclqwTvwy7u/YwwID\r\nAQABo1AwTjAdBgNVHQ4EFgQUo5A2tIu+bcUfvGTD7wmEkhXKFjcwHwYDVR0jBBgw\r\nFoAUo5A2tIu+bcUfvGTD7wmEkhXKFjcwDAYDVR0TBAUwAwEB/zANBgkqhkiG9w0B\r\nAQsFAAOCAQEAWJ2rS6Mvlqk3GfEpboezx2J3X7l1z8Sxoqg6ntwB+rezvK3mc9H0\r\n83qcVeUcoH+0A0lSHyFN4FvRQL6X1hEheHarYwJK4agb231vb5erasuGO463eYEG\r\nr4SfTuOm7SyiV2xxbaBKrXJtpBp4WLL/s+LF+nklKjaOxkmxUX0sM4CTA7uFJypY\r\nc8Tdr8lDDNqoUtMD8BrUCJi+7lmMXRcC3Qi3oZJW76ja+kZA5mKVFPd1ATih8TbA\r\ni34R7EQDtFeiSvBdeKRsPp8c0KT8H1B4lXNkkCQs2WX5p4lm99+ZtLD4glw8x6Ic\r\ni1YhgnQbn5E0hz55OLu5jvOkKQjPCW+8Kg==\r\n-----END CERTIFICATE-----",
  "create_time": "2017-12-04 06:49:13",
  "description": "description for certificate",
  "domain": "www.elb.com",
  "id": "3d8a7a02f87a40ed931b719edfe75451",
  "name": "https_certificate",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----\r\n******\r\n-----END RSA PRIVATE KEY-----",
  "tenant_id": "930600df07ac4f66964004041bd3deaf",
  "type": "server",
  "update_time": "2017-12-04 06:49:13"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
