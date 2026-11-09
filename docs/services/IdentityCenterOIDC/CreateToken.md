# CreateToken

获取访问令牌

- 云服务：IdentityCenterOIDC（IdentityCenterOIDC）
- 接口版本：v1
- 请求方式：`POST /v1/tokens`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --client_id
    required    string    body    客户端的唯一标识
  --client_secret
    required    string    body    为客户端生成的秘密字符串。客户端将使用此字符串在后续调用中获得服务的身份验证
  --grant_type
    required    string    body    请求的授权类型。支持授权码、设备代码、客户端凭证和刷新令牌等授权类型
  --code
    optional    string    body    从授权服务接收的授权代码。执行授权授予请求以获取对令牌的访问权限时需要此参数
  --device_code
    optional    string    body    仅在为设备代码授权类型调用此API时使用
  --redirect_uri
    optional    string    body    将接收授权代码的应用程序的位置。用户授权服务将请求发送到此位置
  --refresh_token
    optional    string    body    刷新令牌，此令牌可在访问令牌过期后获取新的访问令牌
  --scopes.[N]
    optional    array<string>    body    客户端定义的作用域列表，表示客户端想要获取的权限。授权后，此列表用于在授予访问令牌时限制权限
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterOIDC CreateToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterOIDC CreateToken --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "client_id": "string",
    "client_secret": "string",
    "code": "string",
    "device_code": "string",
    "grant_type": "authorization_code",
    "redirect_uri": "string",
    "refresh_token": "string",
    "scopes": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterOIDC CreateToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  token_info
    string    包含令牌信息的对象
  token_info.access_token
    string    用于访问分配给用户的IAM身份中心资源的不透明令牌
  token_info.expires_in
    integer    访问令牌的过期时间（以秒为单位）
  token_info.id_token
    string    用于表明用户身份的不透明令牌
  token_info.refresh_token
    string    刷新令牌，此令牌可在访问令牌过期后获取新的访问令牌
  token_info.token_type
    string    用于通知客户端返回的令牌是访问令牌，目前为BearerToken
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "token_info": {
    "access_token": "example_access_token",
    "expires_in": 1684955360,
    "id_token": "example_access_token",
    "refresh_token": null,
    "token_type": "Bearer"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
