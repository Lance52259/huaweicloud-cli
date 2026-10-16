# ShowCatalog

This API is used to query DLI catalog details.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/catalogs/{{catalog_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --catalog_name
    required    string    path    The catalog name.
```

## Examples

```bash
hcloud DLI ShowCatalog --cli-profile=profileName --project_id=value --catalog_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    Creation timestamp.
  description
    string    description
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  name
    string    Name of the catalog mapping on DLI.
  parameters
    object    -
  parameters.{*}
    string    -
  status
    string    Catalog Status. CREATING: Catalog is being created; ACTIVE: Catalog is available for use; FAILED: Catalog creation failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 0,
  "description": "string",
  "is_success": true,
  "name": "string",
  "parameters": {
    "{*}": "string"
  },
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Exception thrown in awaitResult: "
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
