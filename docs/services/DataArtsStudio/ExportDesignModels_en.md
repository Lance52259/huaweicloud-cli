# ExportDesignModels

Export service data based on request parameters. The following data can be exported: code table, data standard, atomic metric, derivative metric, compound metric, summary table, service metric, theme, process, logical model, physical model, dimension, and fact table.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/export-model`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --asyn
    optional    boolean    body    Indicates whether to export data asynchronously. The options are true (asynchronous) and false (synchronous).
  --biz_catalog_id
    optional    string    body    ID of the service layer, which is a string
  --biz_catalog_id_list.[N]
    optional    array<string>    body    ID of the service layer, which is a string
  --directory_id
    optional    string    body    Directory ID, which is a string
  --ids.[N]
    optional    array<string>    body    List of exported object IDs, for example, IDs of several logical models. The list is a string.
  --model_id
    optional    string    body    ID of the relational model to which the model belongs. This parameter is required for exporting a relational model. The ID is a string.
  --type
    optional    string    body    Exported service type. The options are ER (relational modeling), Directory_CodeTable (code table directory), Directory_Standard (standard directory), DIM (dimension modeling), codeTable (code table), and dataStandard. directory_id is used to export code tables and data standards in a specified directory. model_id and biz_catalog_id are used to export specified models and service tables in a directory. import_bizcatalog is used to export the process architecture. import_bizmetric is used to export service indicators.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ExportDesignModels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ExportDesignModels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asyn": true,
    "biz_catalog_id": "string",
    "biz_catalog_id_list": [
      {}
    ],
    "directory_id": "string",
    "ids": [
      {}
    ],
    "model_id": "string",
    "type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ExportDesignModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.uuid
    string    Unique ID returned by the import API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "uuid": "fd653968-864b-45f6-9842-2b125d2dbfb9"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
