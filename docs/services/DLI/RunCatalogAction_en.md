# RunCatalogAction

This API is used to create information about the metadata catalog (CATALOG) that binds or unbinds DLI to services such as lakeformation,  including the DLI CATALOG name, external CATALOG name, and type. The type is reserved. Currently, only lakeformation is supported.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/catalogs/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Catalog operation: bind or unbind.
  --name
    required    string    body    Name of the catalog mapping on DLI.
  --parameters.{*}
    required    string    body    -
  --description
    optional    string    body    Description message of catalog.
```

## Examples

1. Run `hcloud DLI RunCatalogAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI RunCatalogAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "description": "value",
    "name": "value",
    "parameters": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI RunCatalogAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    System prompt information may be empty when execution is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "string"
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
