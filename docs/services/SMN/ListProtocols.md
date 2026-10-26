# ListProtocols

查询SMN支持的协议列表。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/notifications/protocols`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud SMN ListProtocols --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  protocols.[N]
    array<string>    协议列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "protocols": [
    "http",
    "https",
    "sms",
    "email"
  ],
  "request_id": "57fbbbfe41054fac8d3b12aa8a670e6e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
