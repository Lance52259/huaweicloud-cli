# ListInstanceId

查询域名关联的实例ID

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/aad/protected-domains/{{domain_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    域名ID
```

## 请求示例

```bash
hcloud AAD ListInstanceId/v1 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_ids.[N]
    array<string>    实例ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_ids": [
    "c81cXXXX-XXXX-XXXX-XXXX-XXXXb984"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
