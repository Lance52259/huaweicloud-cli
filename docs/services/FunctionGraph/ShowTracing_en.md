# ShowTracing

This API is used to query the tracing configuration of a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/tracing`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
```

## Examples

```bash
hcloud FunctionGraph ShowTracing --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tracing_ak
    string    AK of APM.
  tracing_sk
    string    SK of APM.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tracing_ak": "xxx",
  "tracing_sk": "******"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "FSS.0403",
  "error_msg": "invalid token"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FSS.0404",
  "error_msg": "can not find tracing aksk"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "FSS.0500",
  "error_msg": "xxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
