# ListLandingZoneVersion

列出Landing Zone版本列表。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/landing-zone/version`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud RGC ListLandingZoneVersion --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].version
    string    Landing Zone版本。
  [N].release_date
    string    Landing Zone版本发布时间。
  [N].release_notes
    string    Landing Zone版本发布说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templates": [
    {
      "release_date": "string",
      "release_notes": "string",
      "version": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
