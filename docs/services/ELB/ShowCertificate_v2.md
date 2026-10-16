# ShowCertificate

查询指定SSL证书的详情信息。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/certificates/{{certificate_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --certificate_id
    required    string    path    证书id。
```

## 请求示例

```bash
hcloud ELB ShowCertificate/v2 --cli-profile=profileName --project_id=value --certificate_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "admin_state_up": true,
  "certificate": "-----BEGIN CERTIFICATE-----\nMIICuzCCAaMCBHJWYb0wDQYJKoZIhvcNAQEFBQAwGTEXMBUGA1UEAwwOd3d3Lmh1\nYXdlaS5jb20wHhcNMjAwNTI3MDQxMDMxWhcNNDAwNTIyMDQxMDMxWjAZMRcwFQYD\nVQQDDA53d3cuaHVhd2VpLmNvbTCLw4mnpeVvDRVFHujc6gXGTzIKLauHNT9WoylyCK1XwiVTvcqTN15wrjVxj2z\n4A26afYMtCXO4y+p5+gzSTGw/+gIlIS1oe4fc58eeXa6Z6XbiOg2619NUnduYj6P\ng+g3ZRmDJbRvO38QaWTuCYX3dv8CAwEAAaMQMA4wDAYDVR0TAQH/BAIwADANBgkq\nhkiG9w0BAQUFAAOCAQEACMHGGnFAALqzjaKZEGn6Fw+OO4t8EWKi1o2NcDhJooPQ\nMTbSBWyJ9QlIldDJdrQ1nluK0kjwYXUyuNGcOOfZOjh3YqFSWwKAYw33Sik8zzTB\nY/jhtUXqMn+NY5b/RSnOndqCrmZitb8uzlFjZnxNQ6cg1htAJvXFFfaFsPHd98ka\nI9nyXn/OFYe3xe+Nj+Q/EcxM0KMeXy8jTyY7XzJ1oaDEDi5LxWQqgorTHy0/edCB\nKzSLz7fbSBNHkTvK39pfSDRYkhZU+h8xDCMgupPDbQzH94v4emlG7J3l5V5h61mI\nKK+zBq1Mb7Mak4pOdGIxrM2A1C4eB8T/BoETOaHtzQ==\n-----END CERTIFICATE-----",
  "create_time": "2020-05-28 08:30:09",
  "description": "",
  "domain": null,
  "expire_time": "2040-05-22 04:10:31",
  "id": "14aaf48b2f834c2c98cafc65513f7f24",
  "name": "cetificate-server",
  "private_key": "-----BEGIN PRIVATE KEY----- ****** -----END PRIVATE KEY-----",
  "tenant_id": "060576782912242762f9ec014dd2f1148",
  "type": "server",
  "update_time": "2020-05-28 08:30:09"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
