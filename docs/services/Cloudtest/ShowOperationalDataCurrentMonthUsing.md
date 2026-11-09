# ShowOperationalDataCurrentMonthUsing

成功返回运行面板信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v2/projects/{{service_id}}/dashboard/run-panel`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
```

## 请求示例

```bash
hcloud Cloudtest ShowOperationalDataCurrentMonthUsing --cli-profile=profileName --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alert_success_rate
    integer    告警成功比率，恒为1
  running_tasks
    integer    正在运行的任务个数
  total_alerts
    integer    总告警数
  total_days
    integer    总运行天数
  total_runs
    integer    总运行个数
  total_tasks
    integer    总任务个数
  work_item_count
    integer    工作项个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alert_success_rate": 1,
  "running_tasks": 1,
  "total_alerts": 0,
  "total_days": 201,
  "total_runs": 2101,
  "total_tasks": 13,
  "work_item_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
