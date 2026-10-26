# Login

第三方用户的登录验证

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /services/care/login`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-auth-key
    required    string    header    第三方账户的密码
  --x-auth-user
    required    string    header    第三方账户名称
```

## 请求示例

```bash
hcloud ManageOneOCHCS Login --cli-profile=profileName --x-auth-key=value --x-auth-user=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
