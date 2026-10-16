# ListInstanceHealthReportTasks

获取实例健康报告任务列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/health-report/{{instance_id}}/get-instance-health-report-task-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_at
    optional    string    query    结束时间（Unix时间戳，毫秒）
  --page_num
    optional    string    query    页码
  --page_size
    optional    string    query    每页记录数
  --start_at
    optional    string    query    开始时间（Unix时间戳，毫秒）
```

## 请求示例

1. 执行 `hcloud DAS ListInstanceHealthReportTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListInstanceHealthReportTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_at": "value",
    "page_num": "value",
    "page_size": "value",
    "start_at": "value"
  }
}
```

```bash
hcloud DAS ListInstanceHealthReportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    诊断报告总数
  health_report_task_list.[N].task_id
    string    报告ID
  health_report_task_list.[N].instance_id
    string    实例ID
  health_report_task_list.[N].create_at
    integer    创建时间(Unix timestamp),单位:毫秒
  health_report_task_list.[N].report_status
    string    诊断状态
  health_report_task_list.[N].risk_count
    integer    风险点数量
  health_report_task_list.[N].origin
    string    触发源
  health_report_task_list.[N].start_at
    integer    日报诊断区间的起始时间(Unix timestamp),单位:毫秒
  health_report_task_list.[N].end_at
    integer    日报诊断区间的结束时间(Unix timestamp),单位:毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
