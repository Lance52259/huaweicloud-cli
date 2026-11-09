# RegisterClient

向IAM身份中心注册客户端，这允许客户端启动设备授权，输出应该持久化以便于身份验证请求重用

- 云服务：IdentityCenterOIDC（IdentityCenterOIDC）
- 接口版本：v1
- 请求方式：`POST /v1/clients`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterOIDC RegisterClient --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterOIDC RegisterClient --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "client_name": "string",
    "client_type": "public",
    "grant_types": [
      {}
    ],
    "response_types": [
      {}
    ],
    "scopes": [
      {}
    ],
    "token_endpoint_auth_method": "client_secret_post"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterOIDC RegisterClient --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  client_info
    string    包含客户段注册信息的对象
  client_info.authorization_endpoint
    string    客户端可以请求授权的端点
  client_info.client_id
    string    客户端应用唯一标识
  client_info.client_id_issued_at
    integer    客户端标识符和客户端密钥的注册时间
  client_info.client_secret
    string    为客户端生成的秘密字符串。客户端将使用此字符串在后续调用中获得服务的身份验证
  client_info.client_secret_expires_at
    integer    客户端标识符和客户端密钥失效的时间
  client_info.token_endpoint
    string    客户端可以在其中获取访问令牌的端点
  client_info.scopes.[N]
    array<string>    服务器为客户端注册的作用域列表。后续授权访问令牌时，权限都应该限制在此作用域列表的子集范围内
```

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
