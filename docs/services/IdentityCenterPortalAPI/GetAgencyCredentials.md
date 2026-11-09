# GetAgencyCredentials

获取分配给用户的指定委托或信任委托的STS短期凭证

- 云服务：IdentityCenterPortalAPI（IdentityCenterPortalAPI）
- 接口版本：v1
- 请求方式：`GET /v1/credentials`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --access-token
    required    string    header    创建令牌接口调用签发的访问令牌
  --agency_urn
    required    string    query    委托或信任委托的统一资源名称（URN）
  --target_account_id
    required    string    query    目标账户的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterPortalAPI GetAgencyCredentials --cli-profile=profileName --access-token=value --agency_urn=value --target_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_credentials
    string    分配给用户的指定委托或信任委托的凭证
  agency_credentials.access_key_id
    string    用于临时安全凭证的标识符
  agency_credentials.expiration
    integer    临时安全凭证到期的日期
  agency_credentials.secret_access_key
    string    用于对请求进行签名的密钥
  agency_credentials.session_token
    string    用于临时凭证的令牌
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_credentials": {
    "access_key_id": "example-access-key-id",
    "expiration": 1684955360,
    "secret_access_key": "example-secret-access-key",
    "session_token": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
