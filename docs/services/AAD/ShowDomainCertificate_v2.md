# ShowDomainCertificate

查询域名关联的证书信息

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/domains/{{domain_id}}/certificate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    域名id
```

## 请求示例

```bash
hcloud AAD ShowDomainCertificate/v2 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    域名id
  domain_name
    string    域名
  cert_info.cert_name
    string    证书名称
  cert_info.id
    string    证书id
  cert_info.apply_domain
    string    适用域名
  cert_info.expire_time
    integer    过期时间
  cert_info.expire_status
    integer    过期状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
