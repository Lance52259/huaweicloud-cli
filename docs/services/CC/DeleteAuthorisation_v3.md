# DeleteAuthorisation

网络实例所属租户取消授予云连接实例所属租户加载其网络实例的权限。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{domain_id}}/ccaas/authorisations/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud CC DeleteAuthorisation/v3 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
