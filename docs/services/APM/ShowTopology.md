# ShowTopology

调用链拓扑图。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/view/trace/topology`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --trace_id
    required    string    query    调用链traceId。
```

## 请求示例

```bash
hcloud APM ShowTopology --cli-profile=profileName --trace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  global_trace_id
    string    全局traceId。
  line_list.[N].start_node_id
    integer    开始节点id。
  line_list.[N].end_node_id
    integer    结束节点id。
  line_list.[N].span_id
    string    调用跨度id。
  line_list.[N].client_info.start_time
    integer    开始时间。
  line_list.[N].client_info.time_used
    integer    耗时。
  line_list.[N].client_info.argument
    string    参数信息，比如调用的url信息等。
  line_list.[N].client_info.event_id
    string    event的id。
  line_list.[N].server_info.start_time
    integer    开始时间。
  line_list.[N].server_info.time_used
    integer    耗时。
  line_list.[N].server_info.argument
    string    参数信息，比如调用的url信息等。
  line_list.[N].server_info.event_id
    string    event的id。
  line_list.[N].id
    string    id。
  line_list.[N].hint
    string    获取一条线的提示信息。
  node_list.[N].node_id
    integer    节点id。
  node_list.[N].node_name
    string    节点名称。
  node_list.[N].hint
    string    节点提示字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_trace_id": null,
  "line_list": [
    {
      "client_info": null,
      "end_node_id": 11,
      "hint": "(1)((GET)(/apm2/health/v1/health-check)(200))",
      "id": "1+1",
      "server_info": {
        "argument": "(GET)(/apm2/health/v1/health-check)(200)",
        "event_id": "1",
        "start_time": 1666684411910,
        "time_used": 1
      },
      "span_id": "1",
      "start_node_id": null
    }
  ],
  "node_list": [
    {
      "hint": null,
      "node_id": 11,
      "node_name": "apm-pu-task:suzhou-roma-2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
