# StartDeviceAuthorization

发起设备授权请求

- 云服务：IdentityCenterOIDC（IdentityCenterOIDC）
- 接口版本：v1
- 请求方式：`POST /v1/device/authorize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --client_id
    required    string    body    在IAM身份中心注册的客户端的唯一标识符
  --client_secret
    required    string    body    为客户端生成的秘密字符串。客户端将使用此字符串在后续调用中获得服务的身份验证
  --start_url
    required    string    body    访问门户的URL
```

## 请求示例

```bash
hcloud IdentityCenterOIDC StartDeviceAuthorization --cli-profile=profileName --client_id=value --client_secret=value --start_url=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "device_code": "1234567890123456789012345678901234567890123456789012345678901234",
  "expires_in": 1684955360,
  "interval": 10,
  "user_code": "1234567890123456",
  "verification_uri": "https://example-erification.example.com/erification/url",
  "verification_uri_complete": "https://example-erification-complete.example.com/erification/url"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
