# UpdateOpenIdConnectConfig

修改OpenId Connect身份提供商配置

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-FEDERATION/identity-providers/{{idp_id}}/openid-connect-config`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --idp_id
    required    string    path    身份提供商ID
  --openid_connect_config.access_mode
    optional    string    body    访问方式:
    program_console: 支持编程访问和管理控制台访问方式;
    program: 支持编程访问方式
  --openid_connect_config.authorization_endpoint
    optional    string    body    OpenID Connect身份提供商授权地址；编程访问和管理控制台访问方式值不可为空，编程访问方式值可为空
  --openid_connect_config.client_id
    optional    string    body    在OpenID Connect身份提供商注册的客户端ID
  --openid_connect_config.idp_url
    optional    string    body    OpenID Connect身份提供商标识，对应ID token 中 iss
  --openid_connect_config.response_mode
    optional    string    body    授权请求返回方式，可选值 form_post 或 fragment ；编程访问和管理控制台访问方式值为可选值，编程访问方式值可为空
  --openid_connect_config.response_type
    optional    string    body    授权请求返回的类型；值为id_token ；编程访问和管理控制台访问方式值不可为空，编程访问方式值可为空
  --openid_connect_config.scope
    optional    string    body    授权请求信息范围，编程访问和管理控制台访问方式必选，编程访问方式不可选，可选值：openid 、email、profile，IDP自定义scope，字符集a-zA-Z_0-9 ，1-10个可选值组合空格分割，至少包括openid，顺序无关，总长度最长255字符，例如："openid"、"openid email"、"openid profile" 、"openid email profile"
  --openid_connect_config.signing_key
    optional    string    body    OpenID Connect身份提供商ID Token签名的公钥
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM UpdateOpenIdConnectConfig/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateOpenIdConnectConfig/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "openid_connect_config": {
      "access_mode": "string",
      "authorization_endpoint": "string",
      "client_id": "string",
      "idp_url": "string",
      "response_mode": "fragment",
      "response_type": "id_token",
      "scope": "\"openid\", \"openid email\", \"openid profile\", \"openid email profile\"",
      "signing_key": "string"
    }
  },
  "path": {
    "idp_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM UpdateOpenIdConnectConfig/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  openid_connect_config.access_mode
    string    访问方式:
    program_console: 支持编程访问和管理控制台访问方式;
    program: 支持编程访问方式
  openid_connect_config.idp_url
    string    OpenID Connect身份提供商标识, 对应ID token 中 iss
  openid_connect_config.client_id
    string    在OpenID Connect身份提供商注册的客户端ID
  openid_connect_config.authorization_endpoint
    string    OpenID Connect身份提供商授权地址; 编程访问和管理控制台访问方式值不为空，编程访问方式值可为空
  openid_connect_config.scope
    string    授权请求信息范围，编程访问和管理控制台访问方式必选，编程访问方式不可选，可选值：openid 、email、profile，IDP自定义scope，字符集a-zA-Z_0-9 ，1-10个可选值组合空格分割，至少包括openid，顺序无关，总长度最长255字符，例如："openid"、"openid email"、"openid profile" 、"openid email profile"
  openid_connect_config.response_type
    string    授权请求返回的类型；id_token ；编程访问和管理控制台访问方式值不为空，编程访问方式值可为空
  openid_connect_config.response_mode
    string    授权请求返回方式， form_post 或 fragment ；编程访问和管理控制台访问方式值不为空，编程访问方式值可为空
  openid_connect_config.signing_key
    string    OpenID Connect身份提供商ID Token签名的公钥
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "openid_connect_config": {
    "access_mode": "program_console",
    "authorization_endpoint": "https://accounts.example.com/o/oauth2/v2/auth",
    "client_id": "client_id_example",
    "idp_url": "https://accounts.example.com",
    "response_mode": "form_post",
    "response_type": "id_token",
    "scope": "openid",
    "signing_key": "{\"keys\":[{\"kty\":\"RSA\",\"e\":\"AQAB\",\"use\":\"sig\",\"n\":\"example\",\"kid\":\"kid_example\",\"alg\":\"RS256\"}]}"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0011",
  "error_msg": "Request body is invalid."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
