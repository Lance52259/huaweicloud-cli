# ListCatalogs

Obtain all catalog information of a project.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/catalogs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of single pages
  --offset
    optional    integer    query    Paging offset.
```

## Examples

```bash
hcloud DLI ListCatalogs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  catalogs
    array    All catalog information under the project
  catalogs.create_time
    integer    Creation timestamp.
  catalogs.description
    string    -
  catalogs.name
    string    Name of the catalog mapping on DLI.
  catalogs.parameters
    object    Attribute inclusion type and externalCatalog
  catalogs.parameters.{*}
    string    -
  catalogs.status
    string    Catalog status. CREATING: Catalog is being created; ACTIVE: Catalog is available; FAILED: Catalog failed to create.
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  total_count
    integer    Total number of catalogs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "catalogs": [
    {
      "create_time": 0,
      "description": "string",
      "name": "string",
      "parameters": {
        "{*}": "string"
      },
      "status": "string"
    }
  ],
  "is_success": true,
  "total_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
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
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
