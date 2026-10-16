# ShowTraceEvents

获取一个trace的所有调用链数据。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/view/trace/get-trace-events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --trace_id
    required    string    query    调用链ID。
```

## 请求示例

```bash
hcloud APM ShowTraceEvents --cli-profile=profileName --trace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  span_event_list.[N].env_name
    string    环境名称。
  span_event_list.[N].app_name
    string    组件名称。
  span_event_list.[N].indent
    integer    缩进。
  span_event_list.[N].region
    string    区域。
  span_event_list.[N].host_name
    string    主机名称。
  span_event_list.[N].ip_address
    string    ip地址。
  span_event_list.[N].instance_name
    string    实例名称。
  span_event_list.[N].event_id
    string    event的ID，在一个具体的span下面event的编号，一般是1-1-2这种格式。
  span_event_list.[N].next_spanId
    string    产生下一个span的源的eventId。
  span_event_list.[N].source_event_id
    string    调用方的eventid。
  span_event_list.[N].method
    string    方法名。
  span_event_list.[N].children_event_count
    integer    子event的个数。
  span_event_list.[N].discard.[N].type
    string    类型。
  span_event_list.[N].discard.[N].count
    integer    数量。
  span_event_list.[N].discard.[N].totalTime
    integer    总时间。
  span_event_list.[N].argument
    string    界面展示的参数，每个类型的event自己来实现。
  span_event_list.[N].attachment.{*}
    string    注册信息里面的attachment。
  span_event_list.[N].global_trace_id
    string    vTraceId，虚拟traceId。
  span_event_list.[N].global_path
    string    虚拟traceId经过的path路径。
  span_event_list.[N].trace_id
    string    traceId。
  span_event_list.[N].span_id
    string    span id。
  span_event_list.[N].env_id
    integer    环境id。
  span_event_list.[N].instance_id
    integer    实例id。
  span_event_list.[N].app_id
    integer    组件id。
  span_event_list.[N].biz_id
    integer    应用id。
  span_event_list.[N].domain_id
    integer    租户id。
  span_event_list.[N].source
    string    只有是根event也就是span的时候有值。
  span_event_list.[N].real_source
    string    根event的时候存在，实际调用的url。
  span_event_list.[N].start_time
    integer    开始时间。
  span_event_list.[N].time_used
    integer    耗时。
  span_event_list.[N].code
    integer    状态码，针对http的调用有效。
  span_event_list.[N].class_name
    string    类名。
  span_event_list.[N].is_async
    boolean    是否异步的event。
  span_event_list.[N].tags.{*}
    string    包含用户自定义参数，header或body体里的内容，httpMethod, bizCode，以及后续可能新增参数。
  span_event_list.[N].has_error
    boolean    是否有错误，主要用在span的场景。
  span_event_list.[N].error_reasons
    string    错误原因。
  span_event_list.[N].type
    string    类型，mysql，kafka等。
  span_event_list.[N].http_method
    string    这里的method实际上是tags里面的http_method，只有url监控项才有。
  span_event_list.[N].biz_code
    string    业务状态码的采集。
  span_event_list.[N].id
    string    spanId。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "span_event_list": [
    {
      "app_id": 11,
      "app_name": "apm-pu-task",
      "argument": "(GET)(/apm2/health/v1/health-check)(200)",
      "async": false,
      "attachment": null,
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
      "region": "suzhou-roma-2",
      "source": "/apm2/health/v1/health-check",
      "source_event_id": null,
      "span_id": "1",
      "start_time": 1666684411910,
      "tags": {},
      "time_used": 1,
      "trace_id": "16-1666684411910-1326",
      "type": "Tomcat"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
