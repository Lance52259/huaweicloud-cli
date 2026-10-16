# RegisterClient

向IAM身份中心注册客户端，这允许客户端启动设备授权，输出应该持久化以便于身份验证请求重用

- 云服务：IdentityCenterOIDC（IdentityCenterOIDC）
- 接口版本：v1
- 请求方式：`POST /v1/clients`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --client_name
    required    string    body    客户端名称
  --client_type
    required    string    body    客户端的类型。该服务仅支持public作为客户端类型
  --grant_types.[N]
    required    array<string>    body    客户端可以在令牌端点使用的OAuth2.0授权类型数组
  --response_types.[N]
    required    array<string>    body    客户端可以在授权端点使用的OAuth2.0授权类型数组
  --token_endpoint_auth_method
    required    string    body    向令牌端点发送请求时所需的身份验证方法
  --scopes.[N]
    optional    array<string>    body    客户端定义的作用域列表。授权后，此列表用于在授予访问令牌时限制权限
```

## 请求示例

1. 执行 `hcloud IdentityCenterOIDC RegisterClient --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterOIDC RegisterClient --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "client_name": "value",
    "client_type": "value",
    "grant_types": [
      {}
    ],
    "response_types": [
      {}
    ],
    "scopes": [
      {}
    ],
    "token_endpoint_auth_method": "value"
  }
}
```

```bash
hcloud IdentityCenterOIDC RegisterClient --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "client_info": {
    "authorization_endpoint": "https://example-region-oidc.examplehh.com:443/v1/authorize",
    "client_id": "example_client_id",
    "client_id_issued_at": 1677175760,
    "client_secret": "example_client_secret",
    "client_secret_expires_at": 1684951760,
    "scopes": [
      "openid"
    ],
    "token_endpoint": "https://example-region-oidc.examplehh.com:443/v1/tokens"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
