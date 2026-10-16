# UpdateWarehouseApp

Modifies specified application information in the application repository.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/app-warehouse/apps/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Application record ID in the application repository.
  --app_category
    optional    string    body    Application category.
    **GAME**: game
    **BUSSINESS_INTELLIGENCE**: business intelligence
    **SECURE_STORAGE**: security and storage
    **MULTIMEDIA_AND_CODING**: multimedia and codec
    **PROJECT_MANAGEMENT**: project management
    **PRODUCTIVITY_AND_COLLABORATION**: productivity and collaboration
    **WEB_ADN_APPLICATION**: web page and application development
    **GRAPHIC_DESIGN**: graphic design
    **OTHER**: others.
  --app_description
    optional    string    body    Application description in the application repository.
  --app_extended_info.extended_info.{*}
    optional    string    body    Key-value pair mapping of extended information
  --app_icon
    optional    string    body    > - The default size of an image is 8 KB, that is, 1,024 x 8 bytes.
    > - If the data format is data;image/png;base64,iVBORw0KGgoAAAANS, the actual size is original size x 4/3 + 4 bytes.
  --app_name
    optional    string    body    Application name. Requirements:
    1. Contains letters, digits, underscores (_), and hyphens (-).
    2. Contains 1 to 64 characters.
  --os_type
    optional    string    body    System type. Currently, only Windows is supported.
    * `Linux` -
    * `Windows` -
    * `Other` -
  --version_id
    optional    string    body    Version number. Requirements:
    1. Consists of visible characters.
    2. Contains 1 to 64 characters.
  --version_name
    optional    string    body    Version description. Requirements:
    1. Consists of visible characters.
    2. Contains 1 to 255 characters.
```

## Examples

1. Run `hcloud WorkspaceApp UpdateWarehouseApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateWarehouseApp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_category": "value",
    "app_description": "value",
    "app_extended_info": {
      "extended_info": {
        "{*}": "value"
      }
    },
    "app_icon": "value",
    "app_name": "value",
    "os_type": "value",
    "version_id": "value",
    "version_name": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UpdateWarehouseApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
