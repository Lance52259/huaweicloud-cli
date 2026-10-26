# ShowToken

获取链路追踪应用的token

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/tracing/business/token/{{business_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    string    path    应用id。
```

## 请求示例

```bash
hcloud APM ShowToken --cli-profile=profileName --x-business-id=1 --business_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  token
    string    应用token
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "token": "demo token"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
