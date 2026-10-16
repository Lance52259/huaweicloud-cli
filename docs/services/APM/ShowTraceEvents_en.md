# ShowTraceEvents

This API is used to obtain all data of a trace.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/view/trace/get-trace-events`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --trace_id
    required    string    query    Trace ID.
```

## Examples

```bash
hcloud APM ShowTraceEvents --cli-profile=profileName --trace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
