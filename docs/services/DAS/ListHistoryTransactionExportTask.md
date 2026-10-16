# ListHistoryTransactionExportTask

DAS收集历史事务开关打开后，查询历史事务导出任务列表。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/transaction/{{instance_id}}/get-export-task-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    查询记录数。默认为100,不能为负数,最小值为1,最大值为100。
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询,默认为0(偏移0条数据,表示从第一条数据开始查询),必须为数字,不能为负数。
```

## 请求示例

1. 执行 `hcloud DAS ListHistoryTransactionExportTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListHistoryTransactionExportTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DAS ListHistoryTransactionExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    导出任务列表总大小
  task_list.[N].task_id
    integer    导出任务id
  task_list.[N].instance_id
    string    实例id
  task_list.[N].task_status
    integer    任务状态
  task_list.[N].start_time
    integer    导出任务开始时间
  task_list.[N].end_time
    integer    导出任务结束时间
  task_list.[N].create_at
    integer    导出任务创建时间
  task_list.[N].export_line_num
    integer    导出记录行数
  task_list.[N].download_url
    string    导出文件OBS下载链接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_list": [
    {
      "create_at": 1758522640172,
      "end_time": 1758522650338,
      "export_line_num": 100,
      "instance_id": "2154f176174041c68187401a968faa41in01",
      "start_time": 1758522650001,
      "task_id": 1,
      "task_status": 3
    },
    {
      "create_at": 1758522640173,
      "end_time": 1758522650339,
      "export_line_num": 200,
      "instance_id": "2154f176174041c68187401a968faa41in01",
      "start_time": 1758522650002,
      "task_id": 2,
      "task_status": 3
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
