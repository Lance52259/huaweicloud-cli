# CreateDiagnosisTask

Submit the diagnostic task.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/diagnosis/tasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --extra_properties.[N]
    optional    array<string>    body    Additional parameters (JSON strings) applicable to RDS, DMS, DCS, ELB, etc. The length of this array should correspond to the length of the submitted instance array
  --resource_ids.[N]
    optional    array<string>    body    Instance ID to be diagnosed
  --type
    optional    string    body    The type of the diagnosed instance
```

## Examples

1. Run `hcloud COC CreateDiagnosisTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateDiagnosisTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "extra_properties": [
      {}
    ],
    "resource_ids": [
      {}
    ],
    "type": "value"
  }
}
```

```bash
hcloud COC CreateDiagnosisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    error_code
  error_msg
    string    error_msg
  id
    string    Data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
