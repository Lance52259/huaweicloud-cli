# ListJobs

查询管理面任务中心。当前创建图、关闭图、启动图、删除图、增加备份、导入图、导出图、升级图等操作为异步任务，该API用于查询这些任务的详情。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/graphs/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --endTime
    optional    string    query    任务结束日期，当前只支持日期，不支持时间。格式为：yyyy-MM-dd，比如2019-03-27。
  --graph_name
    optional    string    query    关联的图名称
  --limit
    optional    string    query    每页资源数量的最大值，默认为10。
  --offset
    optional    string    query    本次请求的起始位置，默认为0。
  --startTime
    optional    string    query    任务开始日期，当前只支持日期，不支持时间。格式为：yyyy-MM-dd，比如2019-03-27。
  --status
    optional    string    query    任务状态。取值为：
    
    - running
    - waiting
    - success
    - failed
```

## 请求示例

1. 执行 `hcloud GES ListJobs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES ListJobs/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "endTime": "value",
    "graph_name": "value",
    "limit": "value",
    "offset": "value",
    "startTime": "value",
    "status": "value"
  }
}
```

```bash
hcloud GES ListJobs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
  jobCount
    integer    任务总数
  jobList.[N].jobId
    string    任务ID。
  jobList.[N].status
    string    任务状态。
    
    - pending:等待中
    - running:运行中
    - success:成功
    - failed:失败
  jobList.[N].jobType
    string    任务类型。
  jobList.[N].jobName
    string    任务名称。
  jobList.[N].relatedGraph
    string    关联图名称。
  jobList.[N].beginTime
    string    任务开始时间，格式为UTC,"yyyy-MM-dd'T'HH:mm:ss"
  jobList.[N].endTime
    string    任务结束时间，格式为UTC,"yyyy-MM-dd'T'HH:mm:ss"
  jobList.[N].jobDetail.schemaPath.[N].path
    string    OBS文件路径
  jobList.[N].jobDetail.schemaPath.[N].log
    string    OBS文件导入日志存储文件
  jobList.[N].jobDetail.schemaPath.[N].status
    string    - OBS文件导入状态。
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  jobList.[N].jobDetail.schemaPath.[N].cause
    string    导入失败原因
  jobList.[N].jobDetail.edgesetPath.[N].path
    string    OBS文件路径
  jobList.[N].jobDetail.edgesetPath.[N].log
    string    OBS文件导入日志存储文件
  jobList.[N].jobDetail.edgesetPath.[N].status
    string    - OBS文件导入状态。
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  jobList.[N].jobDetail.edgesetPath.[N].cause
    string    导入失败原因
  jobList.[N].jobDetail.edgesetPath.[N].totalLines
    integer    导入总行数。其值为-1时表示当前版本没有返回该字段。
  jobList.[N].jobDetail.edgesetPath.[N].failedLines
    integer    导入失败行数。其值为-1时表示当前版本没有返回该字段。
  jobList.[N].jobDetail.edgesetPath.[N].successfulLines
    integer    导出成功行数。其值为-1时表示当前版本没有返回该字段。
  jobList.[N].jobDetail.vertexsetPath.[N].path
    string    OBS文件路径
  jobList.[N].jobDetail.vertexsetPath.[N].log
    string    OBS文件导入日志存储文件
  jobList.[N].jobDetail.vertexsetPath.[N].status
    string    - OBS文件导入状态。
    - success：完全成功
    - failed：完全失败
    - partFailed：部分成功
  jobList.[N].jobDetail.vertexsetPath.[N].cause
    string    导入失败原因
  jobList.[N].jobDetail.vertexsetPath.[N].totalLines
    integer    导入总行数。其值为-1时表示当前版本没有返回该字段。
  jobList.[N].jobDetail.vertexsetPath.[N].failedLines
    integer    导入失败行数。其值为-1时表示当前版本没有返回该字段。
  jobList.[N].jobDetail.vertexsetPath.[N].successfulLines
    integer    导出成功行数。其值为-1时表示当前版本没有返回该字段。
  jobList.[N].failReason
    string    任务失败原因
  jobList.[N].jobProgress
    number    任务执行进度，预留字段，暂未使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobCount": 136,
  "jobList": [
    {
      "beginTime": "2018-12-17T12:55:40",
      "endTime": "2018-12-17T12:56:32",
      "jobDetail": {
        "edgesetPath": [
          {
            "cause": null,
            "log": null,
            "path": "hkmovie/edge.csv",
            "status": "success"
          }
        ],
        "schemaPath": [
          {
            "cause": null,
            "log": null,
            "path": "hkmovie/schema.xml",
            "status": "success"
          }
        ],
        "vertexsetPath": null
      },
      "jobId": "ff80808167bb90340167bc3c7b5b026a",
      "jobName": "ImportGraph",
      "jobProgress": 0,
      "jobType": "GraphManagement",
      "relatedGraph": "test1217",
      "status": "success"
    },
    {
      "beginTime": "2018-12-17T13:31:14",
      "endTime": "2018-12-17T13:34:48",
      "jobId": "ff80808167bb90340167bc5d0b1d0358",
      "jobName": "DeleteGraph",
      "jobProgress": 0,
      "jobType": "GraphManagement",
      "relatedGraph": "test1218",
      "status": "success"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "GES.9999",
  "errorMessage": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
