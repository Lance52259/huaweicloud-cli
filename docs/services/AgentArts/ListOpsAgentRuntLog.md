# ListOpsAgentRuntLog

查询agentRun的日志

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/agent-run/{{agent_run_id}}/log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_run_id
    required    string    path    agent_run_id
  --end_time
    required    string    query    结束时间戳
  --log_type
    required    string    query    开始时间戳
  --start_time
    required    string    query    开始时间戳
  --is_desc
    optional    boolean    query    参数解释：表示日志查询的顺序，当前支持顺序（false）或倒序查询（true）
  --keyword
    optional    string    query    关键字查询
  --limit
    optional    integer    query    每次返回的数量
  --line_num
    optional    string    query    行数，首次为空，后面上一次的最后一个的line_num
  --resource_type
    optional    string    query    智能体类型,agent单智能体,multiagents,workflow工作流
  --scroll_id
    optional    string    query    分页查询时，若上次查询的返回结果中包含字段scrollId，需要增加该字段参与分页查询
  --user_id
    optional    string    query    用户id,兼容officeclaw场景传用户id
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsAgentRuntLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsAgentRuntLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "agent_run_id": "value"
  },
  "query": {
    "end_time": "value",
    "is_desc": true,
    "keyword": "value",
    "limit": 1,
    "line_num": "value",
    "log_type": "value",
    "resource_type": "value",
    "scroll_id": "value",
    "start_time": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsAgentRuntLog --cli-profile=profileName --cli-jsonInput=request.json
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
