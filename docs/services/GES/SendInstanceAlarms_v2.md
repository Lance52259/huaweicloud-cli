# SendInstanceAlarms

发送业务面实例告警

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v1.0/instance-alarms`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud GES SendInstanceAlarms/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.7016",
  "error_msg": "The request body or header is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
