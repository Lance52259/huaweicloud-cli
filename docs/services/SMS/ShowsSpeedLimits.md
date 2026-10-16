# ShowsSpeedLimits

按时间段查询迁移任务的迁移速率。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/tasks/{{task_id}}/speed-limit`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    查询限速信息的任务ID
```

## 请求示例

```bash
hcloud SMS ShowsSpeedLimits --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  speed_limit.[N].start
    string    时间段开始时间，格式：XX:XX。
  speed_limit.[N].end
    string    时间段结束时间，格式：XX:XX。
  speed_limit.[N].speed
    integer    时间段的速率，0-1000的整数，单位：Mbit/s。
  speed_limit.[N].over_speed_threshold
    number    停止迁移的超速阈值。 是一个迁移速率的保护机制，超出该阈值会停止任务。它主要用于控制迁移过程中资源（特别是网络带宽）的消耗，确保系统的整体性能不受单一迁移任务影响 单位是百分比
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "speed_limit": [
    {
      "end": "23:59",
      "over_speed_threshold": 50,
      "speed": 1000,
      "start": "00:00"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
