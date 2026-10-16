# ListMetadataAomPromGet

This API is used to query the metadata of time series and corresponding tags.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v1/{{project_id}}/aom/api/v1/metadata`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud AOM ListMetadataAomPromGet/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Response status.
  data
    object    Metadata information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "aggregator_openapi_v2_regeneration_count": [
      {
        "help": "[ALPHA] Counter of OpenAPI v2 spec regeneration count broken down by causing APIService name and reason.",
        "type": "counter",
        "unit": ""
      }
    ]
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error": "param is invalid.",
  "errorType": "bad_param",
  "status": "error"
}
```
### Error response example (HTTP 403)

```json
{
  "error": "auth project_id not pass.",
  "errorType": "auth",
  "status": "error"
}
```
### Error response example (HTTP 422)

```json
{
  "error": "expression can't be executed.",
  "errorType": "excution",
  "status": "error"
}
```
### Error response example (HTTP 503)

```json
{
  "error": "query timed out in query execution.",
  "errorType": "timeout",
  "status": "error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
