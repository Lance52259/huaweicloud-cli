# CreateTracingBusiness

This API is used to create an application for tracing.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/tracing/business/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --descp
    required    string    body    Description.
  --display_name
    required    string    body    Name displayed in the CMDB tree.
  --name
    required    string    body    Application name.
  --cmdb_datasource_type
    optional    string    body    Agent type. Options: **OTEL** and **SKYWALKING** (default).
  --eps_id
    optional    string    body    Enterprise project ID. **0**: ID of the default project.
```

## Examples

1. Run `hcloud APM CreateTracingBusiness --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM CreateTracingBusiness --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cmdb_datasource_type": "value",
    "descp": "value",
    "display_name": "value",
    "eps_id": "value",
    "name": "value"
  }
}
```

```bash
hcloud APM CreateTracingBusiness --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": 404547,
  "ok": "ok"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
