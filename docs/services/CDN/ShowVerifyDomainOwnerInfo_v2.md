# ShowVerifyDomainOwnerInfo

用于查询域名归属校验信息

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/domains/{{domain_name}}/domain-verifies`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    path    域名
```

## 请求示例

```bash
hcloud CDN ShowVerifyDomainOwnerInfo/v2 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dns_verify_type
    string    DNS解析类型。取值意义：
    - TXT：TXT记录
  dns_verify_name
    string    DNS解析主机记录名称。
  file_verify_url
    string    文件校验URL地址。
  domain_name
    string    加速域名。
  verify_domain_name
    string    校验域名。
  file_verify_filename
    string    文件校验的校验文件名。
  verify_content
    string    校验值，解析值或者文件内容。
  file_verify_domains.[N]
    array<string>    文件校验域名列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dns_verify_name": "cdn_verification",
  "dns_verify_type": "TXT",
  "domain_name": "image.example.com",
  "file_verify_domains": [
    "example.com",
    "image.example.com"
  ],
  "file_verify_filename": "verification.html",
  "file_verify_url": "http://example.com/verification.html",
  "verify_content": "202************9e36",
  "verify_domain_name": "example.com"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
