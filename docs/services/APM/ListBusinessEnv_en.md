# ListBusinessEnv

This API is used to query a region's environments on which URLs are added for tracing.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/transaction/business-env`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    body    Application ID.
  --end_time
    optional    string    body    End time.
  --region
    optional    string    body    Region name.
  --start_time
    optional    string    body    Start time.
```

## Examples

1. Run `hcloud APM ListBusinessEnv --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ListBusinessEnv --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "business_id": 1,
    "end_time": "value",
    "region": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud APM ListBusinessEnv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "env_entry_list": [
    {
      "env_id": 48,
      "env_name": "apm-api:cn-east-204-az1"
    },
    {
      "env_id": 51,
      "env_name": "config-web:cn-east-204"
    },
    {
      "env_id": 52,
      "env_name": "lubanops-web:cn-east-204"
    },
    {
      "env_id": 295,
      "env_name": "lubanops-api:cn-east-204"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
