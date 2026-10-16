# ListSlowLogExportTask

获取慢日志导出任务列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-export-task-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --cur_page
    optional    integer    query    页码
  --export_type
    optional    string    query    导出类型，取值范围：slowsql、slowsqldetails
  --per_page
    optional    integer    query    每页记录数
```

## 请求示例

1. 执行 `hcloud DAS ListSlowLogExportTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSlowLogExportTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "export_type": "value",
    "per_page": 1
  }
}
```

```bash
hcloud DAS ListSlowLogExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  task_list.[N].task_id
    integer    任务ID
  task_list.[N].instance_id
    string    实例ID
  task_list.[N].task_status
    integer    任务状态
  task_list.[N].create_at
    integer    任务创建时间（Unix timestamp），单位：毫秒
  task_list.[N].start_time
    integer    任务开始时间（Unix timestamp），单位：毫秒
  task_list.[N].end_time
    integer    任务结束时间（Unix timestamp），单位：毫秒
  task_list.[N].download_url
    string    下载地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_list": [
    {
      "create_at": 0,
      "download_url": "string",
      "end_time": 0,
      "instance_id": "string",
      "start_time": 0,
      "task_id": 0,
      "task_status": 0
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
