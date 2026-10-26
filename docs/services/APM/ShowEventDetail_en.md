# ShowEventDetail

This API is used to query event details.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/view/trace/get-event-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --env_id
    required    integer    query    Environment ID.
  --event_id
    required    string    query    Event ID.
  --span_id
    required    string    query    Span ID.
  --trace_id
    required    string    query    Trace ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ShowEventDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowEventDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ShowEventDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
