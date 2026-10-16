# ListHealthReportTask

查询实例健康诊断报告列表。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/get-instance-health-report-task-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --instance_id
    required    string    path    实例ID。
  --end_at
    required    integer    query    结束时间（Unix timestamp），单位：毫秒。
  --start_at
    required    integer    query    开始时间（Unix timestamp），单位：毫秒。
  --limit
    optional    integer    query    每页记录数，默认为10，最大取值200。
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DAS ListHealthReportTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListHealthReportTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "limit": 1,
    "offset": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListHealthReportTask --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    创建时间（Unix timestamp），单位：毫秒。
  health_report_task_list.[N].report_status
    string    诊断状态
  health_report_task_list.[N].risk_count
    integer    风险点数量
  health_report_task_list.[N].origin
    string    触发源
  health_report_task_list.[N].start_at
    integer    日报诊断区间的起始时间（Unix timestamp），单位：毫秒。
  health_report_task_list.[N].end_at
    integer    日报诊断区间的结束时间（Unix timestamp），单位：毫秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "health_report_task_list": [
    {
      "create_at": 1727200803179,
      "end_at": 1727150400211,
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "origin": "SYSTEM",
      "report_status": "SUCCESS",
      "risk_count": 1,
      "start_at": 1727064000211,
      "task_id": "8aa02bb1-ca4a-4724-ad3b-00993d6e08e0"
    }
  ],
  "total": 22
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
