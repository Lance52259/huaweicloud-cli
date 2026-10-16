# ShowJobResource

This API is used to view resource information of a package group in a project.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/resources/{{resource_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_name
    required    string    path    Resource name.
  --group
    optional    string    query    -
```

## Examples

```bash
hcloud DLI ShowJobResource --cli-profile=profileName --project_id=value --resource_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    UNIX time when a resource package is uploaded. The timestamp is in milliseconds.
  owner
    string    Owner of the resource package.
  resource_name
    string    Resource name.
  resource_type
    string    Resource type.
  status
    string    Value **UPLOADING** indicates that the module package is being uploaded.
    Value **READY** indicates that the resource package has been uploaded.
    Value **FAILED** indicates that the resource package fails to be uploaded.
  underlying_name
    string    Name of the resource packages in a queue.
  update_time
    integer    UNIX time when the uploaded resource package is updated. The timestamp is in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 0,
  "owner": "string",
  "resource_name": "luxor-router-1.1.1.jar",
  "resource_type": "jar",
  "status": "READY",
  "underlying_name": "3efffb4f-40e9-455e-8b5a-a23b4d355e46_luxor-router-1.1.1.jar",
  "update_time": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
