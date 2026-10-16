# HandleCocIncident

HandleCocIncident Handling Event Tickets

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/incident/handle`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --incident_num
    required    string    body    event ticket number
  --operate_key
    required    string    body    operation type
  --operator
    required    string    body    operator ID
  --parameter.{*}
    optional    object    body    input parameter.
```

## Examples

1. Run `hcloud COC HandleCocIncident --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC HandleCocIncident --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "incident_num": "value",
    "operate_key": "value",
    "operator": "value",
    "parameter": {
      "{*}": "value"
    }
  }
}
```

```bash
hcloud COC HandleCocIncident --cli-profile=profileName --cli-jsonInput=request.json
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
  data
    object    HandleExternalIncidentResponseData
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
