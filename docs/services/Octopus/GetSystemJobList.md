# GetSystemJobList

查询内部作业列表

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/system-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_id
    optional    string    query    输入数据id
  --end_time
    optional    integer    query    最大更新时间，UTC标准时间毫秒时间戳
  --id
    optional    integer    query    作业id
  --job_types.[N]
    optional    array<string>    query    作业类型
  --limit
    optional    integer    query    返回个数上限
  --offset
    optional    integer    query    查询偏移量
  --sort
    optional    string    query    排序
  --start_time
    optional    integer    query    最小创建时间，UTC标准时间毫秒时间戳
  --statuses.[N]
    optional    array<string>    query    作业状态
  --workspace_id
    optional    string    query    工作空间id
```

## 请求示例

1. 执行 `hcloud Octopus GetSystemJobList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus GetSystemJobList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "data_id": "value",
    "end_time": 1,
    "id": 1,
    "job_types.[N]": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "sort": "value",
    "start_time": 1,
    "statuses.[N]": [
      "value1"
    ],
    "workspace_id": "value"
  }
}
```

```bash
hcloud Octopus GetSystemJobList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info
    string    元数据
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    实际返回信息
  payload.list
    array    内部作业列表
  payload.list.create_at
    integer    创建时间，UTC标准时间毫秒时间戳
  payload.list.data_id
    string    数据ID
  payload.list.end_at
    integer    运行结束时间，作业未结束不返回该字段，UTC标准时间毫秒时间戳
  payload.list.id
    integer    作业ID
  payload.list.job_type
    string    作业类型。PACKAGE_IMPORT：数据包导入，PACKAGE_DELETE：数据包删除，SCENARIO_AUTO_MINING：场景挖掘，SCENARIO_TO_SIM：转仿真场景，FRAME_EXTRACT：数据抽帧，SCENARIO_EXTRACT：场景提取
  payload.list.msg_code
    integer    错误码，作业状态正常不返回该字段
  payload.list.msg_error
    string    错误原因，作业状态正常不返回该字段
  payload.list.project_id
    string    项目id
  payload.list.resource_spec
    string    资源规格
  payload.list.running_duration
    integer    运行时长，作业未开始运行不返回该字段，毫秒单位(k8s运行时长)
  payload.list.start_at
    integer    开始运行时间，作业未开始运行不返回该字段，UTC标准时间毫秒时间戳
  payload.list.status
    string    作业状态。QUEUING：排队中，SUBMIT_FAILED：提交失败，RUNNING：运行中，RUN_FAILED：运行异常，FINISHED：已完成，STOPPED：已停止，LAUNCHING：启动中，UPLOADING：上传中，UPLOAD_FAILED：上传失败
  payload.list.submitting_duration
    integer    提交时长，毫秒单位(作业创建到k8s开始运行的时长)
  payload.list.update_at
    integer    更新时间，UTC标准时间毫秒时间戳
  payload.list.workspace_id
    string    工作空间id
  payload.page_info
    string    -
  payload.page_info.limit
    integer    返回个数上限
  payload.page_info.offset
    integer    查询偏移量
  payload.page_info.total
    integer    资源总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "list": [
      {
        "create_at": 0,
        "data_id": "string",
        "end_at": 0,
        "id": 0,
        "job_type": "PACKAGE_IMPORT",
        "msg_code": 0,
        "msg_error": "string",
        "project_id": "string",
        "resource_spec": "string",
        "running_duration": 0,
        "start_at": 0,
        "status": "QUEUING，SUBMIT_FAILED，RUNNING，RUN_FAILED，FINISHED，STOPPED，LAUNCHING，UPLOADING，UPLOAD_FAILED",
        "submitting_duration": 0,
        "update_at": 0,
        "workspace_id": "string"
      }
    ],
    "page_info": {
      "limit": 0,
      "offset": 0,
      "total": 0
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
