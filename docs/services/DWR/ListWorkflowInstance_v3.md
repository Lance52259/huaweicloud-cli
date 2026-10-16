# ListWorkflowInstance

本接口用于查询用户工作流的实例列表。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/workflowexecutions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_name
    required    string    query    工作流名称。
  --end_time
    optional    string    query    查询终止时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间。若终止时间未填写，以起始时间后退3天未终止时间。若均未填写，默认查询最近3天数据。
  --limit
    optional    integer    query    请求返回的最大记录条数。分页查询，每页显示的条目数量，最大数量200，超过200后只返回200
  --offset
    optional    integer    query    查询的起始位置。start大于等于1，最大1000，不设置则取默认值1。
  --start_time
    optional    string    query    查询开始时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间。若起始时间未填写，以终止时间前推3天为起始时间
  --status
    optional    string    query    需要过滤的流程实例状态
    
    最小长度：0
    
    最大长度：64
    
    枚举值：
    
    success
    
    fail
    
    running
    
    timeout
    
    cancel
```

## 请求示例

1. 执行 `hcloud DWR ListWorkflowInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR ListWorkflowInstance/v3 --skeleton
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
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud DWR ListWorkflowInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    满足条件的运行实例个数。
  executions.[N].graph_urn
    string    工作流URN
  executions.[N].execution_urn
    string    工作流实例URN
  executions.[N].started_at
    string    工作流实例启动时间
  executions.[N].execution_type
    string    工作流执行方式。APICALL代表为通过API方式触发。
  executions.[N].stopped_at
    string    工作流停止时间。
  executions.[N].execution_state
    string    工作流运行状态。success,fail,running,timeout,cancel
  executions.[N].execution_name
    string    工作流名称。
  is_truncated
    boolean    表明是否本次返回的结果列表被截断。true：表示本次没有返回全部结果。false：表示本次已经返回了全部结果。
  next_offset
    integer    如果本次没有返回全部结果，响应请求中将包含此字段，用于标明本次请求列举到的最后一个工作流实例。后续请求可以指定Marker等于该值来列举剩余的工作流实例。如果is_truncated为false，该字段不会返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
