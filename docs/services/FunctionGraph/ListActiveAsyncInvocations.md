# ListActiveAsyncInvocations

获取函数异步调用活跃请求列表

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/active-async-invocations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --limit
    optional    string    query    本次查询最大返回的数据条数，最大值500，默认值100
  --marker
    optional    string    query    本次查询起始位置，默认值0
  --query_begin_time
    optional    string    query    搜索起始时间（格式为YYYY-MM-DD'T'HH:mm:ss,UTC时间）。如果不指定默认为当前时间前1小时
  --query_end_time
    optional    string    query    搜索结束时间（格式为YYYY-MM-DD'T'HH:mm:ss,UTC时间）。如果不指定默认为当前时间
  --requests
    optional    string    query    需要查询的异步请求ID, 多个请求id使用','分割， 最大支持10个请求id查询。如果不指定，默认查询所有异步调用记录
  --status
    optional    string    query    本次查询指定的异步调用状态，支持5种状态，如果不指定，则查询所有状态的调用记录
    WAIT: 等待
    RUNNING: 执行中
    SUCCESS: 执行成功
    FAIL: 执行失败
    DISCARD: 请求丢弃
```

## 请求示例

1. 执行 `hcloud FunctionGraph ListActiveAsyncInvocations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ListActiveAsyncInvocations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "function_urn": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "marker": "value",
    "query_begin_time": "value",
    "query_end_time": "value",
    "requests": "value",
    "status": "value"
  }
}
```

```bash
hcloud FunctionGraph ListActiveAsyncInvocations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  invocations.[N].request_id
    string    异步调用请求ID
  invocations.[N].status
    string    异步调用状态，支持5种状态
    WAIT: 等待
    RUNNING: 执行中
    SUCCESS: 执行成功
    FAIL: 执行失败
    DISCARD: 请求丢弃
  invocations.[N].error_message
    string    异步调用错误信息，如果执行成功，则返回空
  invocations.[N].error_code
    integer    异步调用错误码，如果执行成功，则返回0
  invocations.[N].start_time
    string    异步调用开始时间（格式为YYYY-MM-DD'T'HH:mm:ss,UTC时间）。
  invocations.[N].end_time
    string    异步调用结束时间（格式为YYYY-MM-DD'T'HH:mm:ss,UTC时间）。
  count
    integer    查询数据总条数
  next_marker
    integer    查询下一页的起始位置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "invocations": [
    {
      "end_time": "2019-10-25T15:37:27",
      "error_code": 0,
      "error_message": "",
      "request_id": "403fcbd6-ec41-401f-9fa7-386f3d3d****",
      "start_time": "2019-10-25T15:37:27",
      "status": "SUCCESS"
    }
  ],
  "next_marker": 1
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "FSS.0403",
  "error_msg": "invalid token"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.0404",
  "error_msg": "can not find function"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "FSS.0500",
  "error_msg": "xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
