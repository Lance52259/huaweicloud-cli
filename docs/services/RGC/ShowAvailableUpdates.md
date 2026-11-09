# ShowAvailableUpdates

查询Landing Zone当前是否需要升级更新。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/landing-zone/available-updates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud RGC ShowAvailableUpdates --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  baseline_update_available
    boolean    用户当前的Landing Zone版本是否为最新版本。
  control_update_available
    boolean    当前账号下是否有新的控制策略。
  landing_zone_update_available
    boolean    Landing Zone是否可更新。
  service_landing_zone_version
    string    Landing Zone当前最新的版本号。
  user_landing_zone_version
    string    用户当前的Landing Zone版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "baseline_update_available": true,
  "control_update_available": true,
  "landing_zone_update_available": true,
  "service_landing_zone_version": "string",
  "user_landing_zone_version": "string"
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
