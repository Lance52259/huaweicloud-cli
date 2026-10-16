# CreateServiceCatalog

Create a service catalog. The ID of the root directory is 0.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/servicecatalogs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --description
    optional    string    body    Description
  --name
    optional    string    body    Name
  --pid
    optional    string    body    Parent catalog ID
```

## Examples

1. Run `hcloud DataArtsStudio CreateServiceCatalog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateServiceCatalog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "pid": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateServiceCatalog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  catalog_id
    string    Catalog ID
  name
    string    Name
  description
    string    Description
  create_time
    integer    Creation time
  create_user
    string    Creator
  update_time
    integer    Update time
  update_user
    string    User who performs an update
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "catalog_id": "2847131b4d5a26c5bd4bfd9d8f63f577",
  "create_time": 1578284788000,
  "create_user": "Tom",
  "description": "this is a demo",
  "name": "demo",
  "update_time": 1578284788000,
  "update_user": "Tom"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
