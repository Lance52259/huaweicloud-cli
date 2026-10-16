# RunDeleteInstance

This API is used to delete an instance.

- Service: ImageSearch (ImageSearch)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/service/{{instance_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
