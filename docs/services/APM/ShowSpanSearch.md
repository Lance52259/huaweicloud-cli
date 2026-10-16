# ShowSpanSearch

span数据查询接口。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/view/trace/span-search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --biz_id
    required    integer    body    应用id。
  --region
    required    string    body    region名称。
  --app_id
    optional    integer    body    组件id。
  --biz_code
    optional    string    body    业务状态码的采集。
  --class_name
    optional    string    body    类名。
  --code
    optional    integer    body    状态码，针对http的调用有效。
  --codes.[N]
    optional    array<integer>    body    字符串格式的的状态码，用于支持多个状态码查询。
  --contain_tags_content
    optional    boolean    body    搜索结果是否包含tags内容详情。
  --domain_id
    optional    integer    body    租户id。
  --end_time_string
    optional    string    body    结束时间。
  --env_id
    optional    integer    body    环境id。
  --error_reasons
    optional    string    body    错误类型。
  --global_path
    optional    string    body    虚拟traceId经过的path路径。
  --global_trace_id
    optional    string    body    vTraceId，虚拟traceId，一个vTraceId对应多个实际的traceId， vTraceId会从开始一直往下应用传输。
  --has_error
    optional    boolean    body    是否有错误。
  --http_method
    optional    string    body    这里的method实际上是tags里面的http_method，只有url监控项才有。
  --instance_id
    optional    integer    body    实例id。
  --is_async
    optional    boolean    body    是否异步的event。
  --order_param.field
    optional    string    body    timeUsed：响应时间，startTime：产生时间。
  --order_param.order
    optional    string    body    ASC：正序，DESC：逆序。
  --page
    optional    integer    body    查询第几页的数据,默认查询第一页。
  --page_size
    optional    integer    body    每一页返回的行数。
  --parameters
    optional    string    body    参数。
  --real_source
    optional    string    body    根event 的时候存在，实际调用的url。
  --real_source_full_match
    optional    boolean    body    是否为精确搜索。
  --source
    optional    string    body    只有是根event也就是span的时候有值。
  --source_full_match
    optional    boolean    body    全匹配搜索。
  --span_id
    optional    string    body    代表一次rpc的调用的id，对于root的调用，值为字符串1，对于当前span调用的下一个spanId编号为1-1,1-2等格式，以此往后类推。
  --start_time
    optional    integer    body    开始时间。
  --start_time_string
    optional    string    body    开始时间。
  --tags.{*}
    optional    string    body    包含用户自定义参数，header或body体里的内容，httpMethod, bizCode，以及后续可能新增参数。
  --tags_content
    optional    string    body    header或body体，或自定义参数，或其他tags里字段的关键词搜索。
  --time_used
    optional    integer    body    耗时。
  --time_used_max
    optional    string    body    最大耗时。
  --time_used_min
    optional    integer    body    最小耗时。
  --trace_id
    optional    string    body    在root的span调用产生的全局id，以此往后透传。
  --type
    optional    string    body    类型。
```

## 请求示例

1. 执行 `hcloud APM ShowSpanSearch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ShowSpanSearch --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_id": 1,
    "biz_code": "value",
    "biz_id": 1,
    "class_name": "value",
    "code": 1,
    "codes": [
      {}
    ],
    "contain_tags_content": true,
    "domain_id": 1,
    "end_time_string": "value",
    "env_id": 1,
    "error_reasons": "value",
    "global_path": "value",
    "global_trace_id": "value",
    "has_error": true,
    "http_method": "value",
    "instance_id": 1,
    "is_async": true,
    "order_param": {
      "field": "value",
      "order": "value"
    },
    "page": 1,
    "page_size": 1,
    "parameters": "value",
    "real_source": "value",
    "real_source_full_match": true,
    "region": "value",
    "source": "value",
    "source_full_match": true,
    "span_id": "value",
    "start_time": 1,
    "start_time_string": "value",
    "tags": {
      "{*}": "value"
    },
    "tags_content": "value",
    "time_used": 1,
    "time_used_max": "value",
    "time_used_min": 1,
    "trace_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud APM ShowSpanSearch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    返回的总数。
  span_info_list.[N].global_trace_id
    string    vTraceId，虚拟traceI。
  span_info_list.[N].global_path
    string    虚拟traceId经过的path路径。
  span_info_list.[N].trace_id
    string    traceId。
  span_info_list.[N].span_id
    string    span id。
  span_info_list.[N].env_id
    integer    环境Iid。
  span_info_list.[N].instance_id
    integer    实例id。
  span_info_list.[N].app_id
    integer    组件id。
  span_info_list.[N].biz_id
    integer    应用id。
  span_info_list.[N].domain_id
    integer    租户id。
  span_info_list.[N].source
    string    只有是根event也就是span的时候有值。
  span_info_list.[N].real_source
    string    根event 的时候存在，实际调用的url。
  span_info_list.[N].start_time
    integer    开始时间。
  span_info_list.[N].time_used
    integer    耗时。
  span_info_list.[N].code
    integer    状态码，针对http的调用有效。
  span_info_list.[N].class_name
    string    类名。
  span_info_list.[N].is_async
    boolean    是否异步。
  span_info_list.[N].tags.{*}
    string    包含用户自定义参数，header或body体里的内容，httpMethod, bizCode，以及后续可能新增参数。
  span_info_list.[N].has_error
    boolean    是否报错。
  span_info_list.[N].error_reasons
    string    报错原因。
  span_info_list.[N].type
    string    类型，mysql，kafka等。
  span_info_list.[N].http_method
    string    这里的method实际上是tags里面的http_method，只有url监控项才有。
  span_info_list.[N].biz_code
    string    业务状态码的采集。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "span_info_list": [
    {
      "app_id": 11,
      "app_name": "apm-pu-task",
      "async": false,
      "biz_code": null,
      "biz_id": 162,
      "class_name": "org/apache/catalina/core/StandardHostValve",
      "code": 200,
      "domain_id": 1,
      "env_id": 11,
      "env_name": "suzhou-roma-2",
      "error_reasons": null,
      "estimated_end_time": null,
      "estimated_start_time": null,
      "global_path": null,
      "global_trace_id": "16-1666684411910-1326",
      "has_error": false,
      "http_method": "GET",
      "instance_id": 16,
      "instance_name": "apm2-apm-pu-task-6b5bbfc84d-gtrrs(172.16.3.7)",
      "is_async": false,
      "real_source": "/apm2/health/v1/health-check",
      "region": "suzhou-roma-2",
      "source": "/apm2/health/v1/health-check",
      "span_id": "1",
      "start_time": 1666684411910,
      "tags": {},
      "time_used": 1,
      "trace_id": "16-1666684411910-1326",
      "type": "Tomcat"
    },
    {
      "app_id": 11,
      "app_name": "apm-pu-task",
      "async": false,
      "biz_code": null,
      "biz_id": 162,
      "class_name": "org/apache/catalina/core/StandardHostValve",
      "code": 200,
      "domain_id": 1,
      "env_id": 11,
      "env_name": "suzhou-roma-2",
      "error_reasons": null,
      "estimated_end_time": null,
      "estimated_start_time": null,
      "global_path": null,
      "global_trace_id": "15-1666684400114-1332",
      "has_error": false,
      "http_method": "GET",
      "instance_id": 15,
      "instance_name": "apm2-apm-pu-task-6b5bbfc84d-rxlhr(172.16.3.39)",
      "is_async": false,
      "real_source": "/apm2/health/v1/health-check",
      "region": "suzhou-roma-2",
      "source": "/apm2/health/v1/health-check",
      "span_id": "1",
      "start_time": 1666684400114,
      "tags": {},
      "time_used": 0,
      "trace_id": "15-1666684400114-1332",
      "type": "Tomcat"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
