# CancelAsyncInvocation

This API is used to stop asynchronous invocation of a function with N concurrent instances. 
When calling this API, set recursive to false and force to true. The API will also stop the function's other concurrent requests and return "4208 function invocation canceled".

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/cancel`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --request_id
    required    string    body    ID of a stopped request.
  --type
    optional    string    body    Stop mode. Options:
    - recursive: The subfunction that is being invoked will be stopped.
    - force: Terminate the runtime directly.
```

## Examples

```bash
hcloud FunctionGraph CancelAsyncInvocation --cli-profile=profileName --project_id=value --function_urn=value --request_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "FSS.0400",
  "error_msg": "Invalid RequestId"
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
  "error_msg": "can not find function"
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
