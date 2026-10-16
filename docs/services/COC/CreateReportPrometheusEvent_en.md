# CreateReportPrometheusEvent

Prometheus Event access

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/event/prometheus/{{integration_key}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --integration_key
    required    string    path    integration ID
  --{*}
    optional    object    body    -
```

## Examples

1. Run `hcloud COC CreateReportPrometheusEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateReportPrometheusEvent --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "{*}": "value"
  },
  "path": {
    "integration_key": "value"
  }
}
```

```bash
hcloud COC CreateReportPrometheusEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
