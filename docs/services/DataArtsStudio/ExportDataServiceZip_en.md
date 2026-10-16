# ExportDataServiceZip

Export all Excel files that contain APIs.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/export/zip`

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
  --api_specific_type_str
    optional    string    body    API data obtaining mode.
  --authorization_status_type
    optional    string    body    -
  --create_user
    optional    string    body    Name of the API creator.
  --description
    optional    string    body    API description,
  --end_time
    optional    string    body    Time when the API creation ends.
  --name
    optional    string    body    API name
  --publish_status_type
    optional    string    body    API release status.
  --start_time
    optional    string    body    Time when the API starts to be created.
  --table_name
    optional    string    body    Name of the database table used by the API.
  --tags.[N]
    optional    array<string>    body    API tag list
```

## Examples

1. Run `hcloud DataArtsStudio ExportDataServiceZip --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ExportDataServiceZip --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_specific_type_str": "value",
    "authorization_status_type": "value",
    "create_user": "value",
    "description": "value",
    "end_time": "value",
    "name": "value",
    "publish_status_type": "value",
    "start_time": "value",
    "table_name": "value",
    "tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ExportDataServiceZip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
        -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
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
