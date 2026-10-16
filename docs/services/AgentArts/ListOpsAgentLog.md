# ListOpsAgentLog

根据条件查询日志

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/agent/{{agent_id}}/log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_id
    required    string    path    agentId
  --end_time
    required    string    query    结束时间戳
  --start_time
    required    string    query    开始时间戳
  --keyword
    optional    string    query    关键字查询
  --limit
    optional    integer    query    每次返回的数量
  --scroll_id
    optional    string    query    分页查询时，若上次查询的返回结果中包含字段scrollId，需要增加该字段参与分页查询
  --span_id
    optional    string    query    span id
  --trace_id
    optional    string    query    调用链id
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsAgentLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsAgentLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "agent_id": "value"
  },
  "query": {
    "end_time": "value",
    "keyword": "value",
    "limit": 1,
    "scroll_id": "value",
    "span_id": "value",
    "start_time": "value",
    "trace_id": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsAgentLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    日志数
  is_query_complete
    boolean    是否查询完成
  logs.[N].content
    string    日志内容
  logs.[N].line_num
    string    日志单行序列号
  logs.[N].labels.{*}
    string    日志标签
  scroll_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.05000001",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
