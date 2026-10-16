# ShowEventDetail

获取event的详情。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/view/trace/get-event-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --env_id
    required    integer    query    环境id。
  --event_id
    required    string    query    event id。
  --span_id
    required    string    query    span id。
  --trace_id
    required    string    query    trace id。
```

## 请求示例

1. 执行 `hcloud APM ShowEventDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ShowEventDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "env_id": 1,
    "event_id": "value",
    "span_id": "value",
    "trace_id": "value"
  }
}
```

```bash
hcloud APM ShowEventDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event_info.env_name
    string    环境名称。
  event_info.app_name
    string    组件名称。
  event_info.indent
    integer    缩进。
  event_info.region
    string    区域。
  event_info.host_name
    string    主机名称。
  event_info.ip_address
    string    ip地址。
  event_info.instance_name
    string    实例名称。
  event_info.event_id
    string    event的ID，在一个具体的span下面event的编号，一般是1-1-2这种格式。
  event_info.next_spanId
    string    产生下一个span的源的eventId。
  event_info.source_event_id
    string    调用方的eventid。
  event_info.method
    string    方法名。
  event_info.children_event_count
    integer    子event的个数。
  event_info.discard.[N].type
    string    类型。
  event_info.discard.[N].count
    integer    数量。
  event_info.discard.[N].totalTime
    integer    总时间。
  event_info.argument
    string    界面展示的参数，每个类型的event自己来实现。
  event_info.attachment.{*}
    string    注册信息里面的attachment。
  event_info.global_trace_id
    string    vTraceId，虚拟traceId。
  event_info.global_path
    string    虚拟traceId经过的path路径。
  event_info.trace_id
    string    traceId。
  event_info.span_id
    string    span id。
  event_info.env_id
    integer    环境id。
  event_info.instance_id
    integer    实例id。
  event_info.app_id
    integer    组件id。
  event_info.biz_id
    integer    应用id。
  event_info.domain_id
    integer    租户id。
  event_info.source
    string    只有是根event也就是span的时候有值。
  event_info.real_source
    string    根event的时候存在，实际调用的url。
  event_info.start_time
    integer    开始时间。
  event_info.time_used
    integer    耗时。
  event_info.code
    integer    状态码，针对http的调用有效。
  event_info.class_name
    string    类名。
  event_info.is_async
    boolean    是否异步的event。
  event_info.tags.{*}
    string    包含用户自定义参数，header或body体里的内容，httpMethod, bizCode，以及后续可能新增参数。
  event_info.has_error
    boolean    是否有错误，主要用在span的场景。
  event_info.error_reasons
    string    错误原因。
  event_info.type
    string    类型，mysql，kafka等。
  event_info.http_method
    string    这里的method实际上是tags里面的http_method，只有url监控项才有。
  event_info.biz_code
    string    业务状态码的采集。
  event_info.id
    string    spanId。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "event_info": {
    "app_id": 11,
    "app_name": "apm-pu-task",
    "argument": "(GET)(/apm2/health/v1/health-check)(200)",
    "async": false,
    "attachment": {
      "appName": "apm-pu-task",
      "bizName": "LubanApm",
      "domainId": "f9b2ea53c6eb48078435d499a3b03419",
      "envName": "suzhou-roma-2",
      "instanceName": "apm2-apm-pu-task-6b5bbfc84d-gtrrs:172.16.3.7:default",
      "projectId": "420a7f6d790349c1bbeec18aefe36404"
    },
    "biz_code": null,
    "biz_id": 162,
    "children_event_count": 0,
    "class_name": "org/apache/catalina/core/StandardHostValve",
    "code": 200,
    "discard": [],
    "domain_id": 1,
    "env_id": 11,
    "env_name": "suzhou-roma-2",
    "error_reasons": null,
    "estimated_end_time": null,
    "estimated_start_time": null,
    "event_id": "1",
    "global_path": null,
    "global_trace_id": "16-1666684411910-1326",
    "has_error": false,
    "host_name": "apm2-apm-pu-task-6b5bbfc84d-gtrrs",
    "http_method": "GET",
    "id": "1+1",
    "indent": 0,
    "instance_id": 16,
    "instance_name": "default",
    "ip_address": "172.16.3.7",
    "is_async": false,
    "method": "invoke",
    "next_spanId": null,
    "real_source": "/apm2/health/v1/health-check",
    "region": null,
    "source": "/apm2/health/v1/health-check",
    "source_event_id": null,
    "span_id": "1",
    "start_time": 1666684411910,
    "tags": {
      "httpMethod": "GET",
      "remoteAddr": "172.16.3.1"
    },
    "time_used": 1,
    "trace_id": "16-1666684411910-1326",
    "type": "Tomcat"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
