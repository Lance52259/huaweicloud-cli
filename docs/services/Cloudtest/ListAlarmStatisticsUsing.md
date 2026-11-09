# ListAlarmStatisticsUsing

查询告警统计数据

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{service_id}}/dashboards/alarm/statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --end_time
    optional    integer    body    结束时间
  --start_time
    optional    integer    body    开始时间
```

## 请求示例

```bash
hcloud Cloudtest ListAlarmStatisticsUsing --cli-profile=profileName --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].block_alert_count
    integer    阻塞告警次数
  [N].exception_alert_count
    integer    异常告警次数
  [N].fail_alert_count
    integer    失败告警次数
  [N].service_id
    string    服务id
  [N].statistics_time
    integer    统计时间
  [N].timeout_alert_count
    integer    超时告警次数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "block_alert_count": 0,
    "exception_alert_count": 0,
    "fail_alert_count": 0,
    "service_id": "d49fbc6b415a499cb983c5e056236f89",
    "statistics_time": 1719212400000,
    "timeout_alert_count": 0
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
