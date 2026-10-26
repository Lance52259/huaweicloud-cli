# UpdateTagForProtectedIp

防护对象设置标签

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`PUT /v1/cnad/protected-ips/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    body    防护ip的id
  --tag
    required    string    body    本地标签
```

## 请求示例

```bash
hcloud AAD UpdateTagForProtectedIp/v1 --cli-profile=profileName --id=value --tag=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
