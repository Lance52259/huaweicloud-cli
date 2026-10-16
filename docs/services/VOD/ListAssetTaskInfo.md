# ListAssetTaskInfo

## 典型场景 ##
  查询媒资任务信息

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id
    optional    string    query    媒资Id
  --create_time_after
    optional    string    query    根据任务创建时间匹配该时间之后的，包含该时间点，格式按照RFC3339，UTC时间，如2020-09-01T18:50:20Z
  --create_time_before
    optional    string    query    根据任务创建时间匹配该时间之前的，不包含该时间点，格式按照RFC3339，UTC时间，如2020-09-01T18:50:20Z
  --end_time_after
    optional    string    query    根据任务结束时间匹配该时间之后的，包含该时间点，格式按照RFC3339，UTC时间，如2020-09-01T18:50:20Z
  --end_time_before
    optional    string    query    根据任务结束时间匹配该时间之前的，不包含该时间点，格式按照RFC3339，UTC时间，如2020-09-01T18:50:20Z
  --limit
    optional    integer    query    返回的每页个数，默认10，最大100，最小1
  --marker
    optional    string    query    标志位，不传默认表示从第一条开始
  --status
    optional    array<string>    query    任务状态
  --type
    optional    string    query    任务类型
```

## 请求示例

1. 执行 `hcloud VOD ListAssetTaskInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListAssetTaskInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "create_time_after": "value",
    "create_time_before": "value",
    "end_time_after": "value",
    "end_time_before": "value",
    "limit": 1,
    "marker": "value",
    "status": [
      "value1"
    ],
    "type": "value"
  }
}
```

```bash
hcloud VOD ListAssetTaskInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].type
    string    任务类型
  results.[N].asset_id
    string    媒资ID
  results.[N].status
    string    转码状态
    - WAITING 等待中
    - PROCESSING 处理中
    - SUCCEED 成功
    - FAILED 失败
  results.[N].create_time
    string    转码下发时间，格式按照RFC3339，UTC时间
  results.[N].end_time
    string    转码结束时间
  results.[N].transcode_result.template_name
    string    转码模板名
  results.[N].transcode_result.progress
    integer    转码进度
  results.[N].transcode_result.start_time
    string    转码开始处理时间，格式按照RFC3339，UTC时间，如2020-09-01T18:50:20Z
  results.[N].transcode_result.waiting_time
    integer    等待时长，单位为秒，当值为非-1时有效
  results.[N].transcode_result.process_time
    integer    处理时长，单位为秒，当值为非-1时有效
  count
    integer    根据条件的总条目数量
  next_marker
    string    下次查询的标志位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "next_marker": "string",
  "results": [
    {
      "asset_id": "string",
      "create_time": "string",
      "end_time": "string",
      "status": "WAITING",
      "transcode_result": {
        "process_time": 0,
        "progress": 0,
        "start_time": "string",
        "template_name": "string",
        "waiting_time": 0
      },
      "type": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
