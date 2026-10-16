# ShowJob2

查询Job的执行状态。对创建图、关闭图、启动图、删除图、导入图等异步API命令下发后，会返回jobId，通过jobId查询任务的执行状态。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs/{{graph_id}}/jobs/{{job_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --job_id
    required    string    path    Job ID。
```

## 请求示例

```bash
hcloud GES ShowJob2/v2 --cli-profile=profileName --project_id=value --graph_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  status
    string    任务状态。
    
    - pending:等待中
    - running:运行中
    - success:成功
    - failed:失败
  job_type
    string    任务类型。
  job_name
    string    任务名称。
  related_graph
    string    关联图名称。
  begin_time
    string    任务开始时间，格式为UTC,"yyyy-MM-dd'T'HH:mm:ss"
  end_time
    string    任务结束时间，格式为UTC,"yyyy-MM-dd'T'HH:mm:ss"
  job_detail.schema_path.[N].path
    string    OBS文件路径。
  job_detail.schema_path.[N].log
    string    OBS文件导入日志存储文件。
  job_detail.schema_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  job_detail.schema_path.[N].cause
    string    导入失败原因。
  job_detail.schema_path.[N].total_lines
    integer    导入总行数。其值为-1时表示当前版本没有返回该字段。
  job_detail.schema_path.[N].failed_lines
    integer    导入失败行数。其值为-1时表示当前版本没有返回该字段。
  job_detail.schema_path.[N].successful_lines
    integer    导入成功行数。其值为-1时表示当前版本没有返回该字段。
  job_detail.edgeset_path.[N].path
    string    OBS文件路径。
  job_detail.edgeset_path.[N].log
    string    OBS文件导入日志存储文件。
  job_detail.edgeset_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  job_detail.edgeset_path.[N].cause
    string    导入失败原因。
  job_detail.edgeset_path.[N].total_lines
    integer    导入总行数。其值为-1时表示当前版本没有返回该字段。
  job_detail.edgeset_path.[N].failed_lines
    integer    导入失败行数。其值为-1时表示当前版本没有返回该字段。
  job_detail.edgeset_path.[N].successful_lines
    integer    导入成功行数。其值为-1时表示当前版本没有返回该字段。
  job_detail.vertexset_path.[N].path
    string    OBS文件路径。
  job_detail.vertexset_path.[N].log
    string    OBS文件导入日志存储文件。
  job_detail.vertexset_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  job_detail.vertexset_path.[N].cause
    string    导入失败原因。
  job_detail.vertexset_path.[N].total_lines
    integer    导入总行数。其值为-1时表示当前版本没有返回该字段。
  job_detail.vertexset_path.[N].failed_lines
    integer    导入失败行数。其值为-1时表示当前版本没有返回该字段。
  job_detail.vertexset_path.[N].successful_lines
    integer    导入成功行数。其值为-1时表示当前版本没有返回该字段。
  fail_reason
    string    任务失败原因
  job_progress
    number    任务执行进度，预留字段，暂未使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2018-11-27T21:39:00",
  "end_time": "2018-11-27T21:39:56",
  "job_detail": {
    "edgeset_path": [
      {
        "cause": null,
        "log": null,
        "path": "ges-ui/auDatas/list_set_edge.csv",
        "status": "success"
      }
    ],
    "schema_path": [
      {
        "cause": null,
        "log": null,
        "path": "ges-ui/auDatas/list_set_schema.xml",
        "status": "success"
      }
    ],
    "vertexset_path": [
      {
        "cause": null,
        "log": null,
        "path": "ges-ui/auDatas/list_set_vertex.csv",
        "status": "success"
      }
    ]
  },
  "job_id": "ff80808167f09aaa0167f19b35ec0305",
  "job_name": "ImportGraph",
  "job_progress": 0,
  "job_type": "GraphManagement",
  "related_graph": "GES_UI_AUTO",
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.8301",
  "error_msg": "can not find job, jobId is ff808081646e81d40164c5fb414b2b1a1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
