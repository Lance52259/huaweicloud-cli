# ExportDataServiceZip

This API is used to export a .zip file that contains all APIs.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/export/zip`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ExportDataServiceZip --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ExportDataServiceZip --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_specific_type_str": "API_SPECIFIC_TYPE_CONFIGURATION",
    "authorization_status_type": "NO_AUTHORIZATION_REQUIRED",
    "create_user": "string",
    "description": "string",
    "end_time": "string",
    "name": "string",
    "publish_status_type": "PUBLISHED",
    "start_time": "string",
    "table_name": "string",
    "tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ExportDataServiceZip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
