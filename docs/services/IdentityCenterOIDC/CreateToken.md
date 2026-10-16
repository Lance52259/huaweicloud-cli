# CreateToken

获取访问令牌

- 云服务：IdentityCenterOIDC（IdentityCenterOIDC）
- 接口版本：v1
- 请求方式：`POST /v1/tokens`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IdentityCenterOIDC CreateToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterOIDC CreateToken --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "client_id": "value",
    "client_secret": "value",
    "code": "value",
    "device_code": "value",
    "grant_type": "value",
    "redirect_uri": "value",
    "refresh_token": "value",
    "scopes": [
      {}
    ]
  }
}
```

```bash
hcloud IdentityCenterOIDC CreateToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
