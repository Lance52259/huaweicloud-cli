# RunDeleteInstance

This API is used to delete an instance.

- Service: ImageSearch (ImageSearch)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/service/{{instance_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_name
    required    string    path    Instance name.
```

## Examples

```bash
hcloud ImageSearch RunDeleteInstance/v1 --cli-profile=profileName --project_id=value --instance_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Calling result when the API is successfully called.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IS.0004",
  "error_msg": "The authentication token is abnormal."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
