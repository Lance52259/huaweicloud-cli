# StartDeviceAuthorization

发起设备授权请求

- 云服务：IdentityCenterOIDC（IdentityCenterOIDC）
- 接口版本：v1
- 请求方式：`POST /v1/device/authorize`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_code
    string    设备在轮询会话令牌时使用的设备码
  expires_in
    integer    设备码失效时间（以秒为单位）
  interval
    integer    指示轮询会话时，客户端在两次尝试之间必须等待的秒数
  user_code
    string    一次性用户验证码。授权正在使用的设备时需要此操作
  verification_uri
    string    使用一次性用户验证码授权设备的验证页面的URI
  verification_uri_complete
    string    客户端可用于自动启动浏览器的备用URL。此过程跳过用户访问验证页面并输入代码的手动步骤
```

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
