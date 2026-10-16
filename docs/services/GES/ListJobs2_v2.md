# ListJobs2

查询管理面任务中心。当前创建图、关闭图、启动图、删除图、增加备份、导入图、导出图、升级图等操作为异步任务，该API用于查询这些任务的详情。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    任务结束日期，当前只支持日期，不支持时间。格式为：yyyy-MM-dd，比如2019-03-27。
  --graph_name
    optional    string    query    关联的图名称。
  --limit
    optional    string    query    每页资源数量的最大值，默认为10。
  --offset
    optional    string    query    本次请求的起始位置，默认为0。
  --start_time
    optional    string    query    任务开始日期，当前只支持日期，不支持时间。格式为：yyyy-MM-dd，比如2019-03-27。
  --status
    optional    string    query    任务状态。取值为：
    
    - running
    - waiting
    - success
    - failed
```

## 请求示例

1. 执行 `hcloud GES ListJobs2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES ListJobs2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "graph_name": "value",
    "limit": "value",
    "offset": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud GES ListJobs2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_count
    integer    任务总数。
  job_list.[N].job_id
    string    任务ID。
  job_list.[N].status
    string    任务状态。
    
    - pending:等待中
    - running:运行中
    - success:成功
    - failed:失败
  job_list.[N].job_type
    string    任务类型。
  job_list.[N].job_name
    string    任务名称。
  job_list.[N].related_graph
    string    关联图名称。
  job_list.[N].begin_time
    string    任务开始时间，格式为UTC,"yyyy-MM-dd'T'HH:mm:ss"。
  job_list.[N].end_time
    string    任务结束时间，格式为UTC,"yyyy-MM-dd'T'HH:mm:ss"。
  job_list.[N].job_detail.schema_path.[N].path
    string    OBS文件路径。
  job_list.[N].job_detail.schema_path.[N].log
    string    OBS文件导入日志存储文件。
  job_list.[N].job_detail.schema_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  job_list.[N].job_detail.schema_path.[N].cause
    string    导入失败原因。
  job_list.[N].job_detail.schema_path.[N].total_lines
    integer    导入总行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].job_detail.schema_path.[N].failed_lines
    integer    导入失败行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].job_detail.schema_path.[N].successful_lines
    integer    导入成功行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].job_detail.edgeset_path.[N].path
    string    OBS文件路径。
  job_list.[N].job_detail.edgeset_path.[N].log
    string    OBS文件导入日志存储文件。
  job_list.[N].job_detail.edgeset_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  job_list.[N].job_detail.edgeset_path.[N].cause
    string    导入失败原因。
  job_list.[N].job_detail.edgeset_path.[N].total_lines
    integer    导入总行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].job_detail.edgeset_path.[N].failed_lines
    integer    导入失败行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].job_detail.edgeset_path.[N].successful_lines
    integer    导入成功行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].job_detail.vertexset_path.[N].path
    string    OBS文件路径。
  job_list.[N].job_detail.vertexset_path.[N].log
    string    OBS文件导入日志存储文件。
  job_list.[N].job_detail.vertexset_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  job_list.[N].job_detail.vertexset_path.[N].cause
    string    导入失败原因。
  job_list.[N].job_detail.vertexset_path.[N].total_lines
    integer    导入总行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].job_detail.vertexset_path.[N].failed_lines
    integer    导入失败行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].job_detail.vertexset_path.[N].successful_lines
    integer    导入成功行数。其值为-1时表示当前版本没有返回该字段。
  job_list.[N].fail_reason
    string    任务失败原因。
  job_list.[N].job_progress
    number    任务执行进度，预留字段，暂未使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_count": 2,
  "job_list": [
    {
      "begin_time": "2018-12-17T12:55:40",
      "end_time": "2018-12-17T12:56:32",
      "job_detail": {
        "edgeset_path": [
          {
            "cause": null,
            "log": null,
            "path": "hkmovie/edge.csv",
            "status": "success"
          }
        ],
        "schema_path": [
          {
            "cause": null,
            "log": null,
            "path": "hkmovie/schema.xml",
            "status": "success"
          }
        ],
        "vertexset_path": null
      },
      "job_id": "ff80808167bb90340167bc3c7b5b026a",
      "job_name": "ImportGraph",
      "job_progress": 0,
      "job_type": "GraphManagement",
      "related_graph": "test1217",
      "status": "success"
    },
    {
      "begin_time": "2018-12-17T13:31:14",
      "end_time": "2018-12-17T13:34:48",
      "job_id": "ff80808167bb90340167bc5d0b1d0358",
      "job_name": "DeleteGraph",
      "job_progress": 0,
      "job_type": "GraphManagement",
      "related_graph": "test1218",
      "status": "success"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.9999",
  "error_msg": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
