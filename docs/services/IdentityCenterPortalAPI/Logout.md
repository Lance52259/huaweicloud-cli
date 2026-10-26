# Logout

向IAM身份中心服务发送API调用，使相应的服务端IAM身份中心登录会话失效。

- 云服务：IdentityCenterPortalAPI（IdentityCenterPortalAPI）
- 接口版本：v1
- 请求方式：`POST /v1/logout`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --access-token
    required    string    header    创建令牌接口调用签发的访问令牌
```

## 请求示例

```bash
hcloud IdentityCenterPortalAPI Logout --cli-profile=profileName --access-token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
