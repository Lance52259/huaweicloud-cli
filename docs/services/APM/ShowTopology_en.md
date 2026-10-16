# ShowTopology

This API is used to query the trace topology.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/view/trace/topology`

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
hcloud APM ShowTopology --cli-profile=profileName --trace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
