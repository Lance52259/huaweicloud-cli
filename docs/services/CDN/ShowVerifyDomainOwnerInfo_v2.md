# ShowVerifyDomainOwnerInfo

用于查询域名归属校验信息

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/domains/{{domain_name}}/domain-verifies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    path    域名
```

## 请求示例

```bash
hcloud CDN ShowVerifyDomainOwnerInfo/v2 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
