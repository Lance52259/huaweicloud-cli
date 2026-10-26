# ImportModels

Import models, relationship modeling, dimension modeling, code tables, service indicators, and process architecture.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/models/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Language
    optional    string    header    Default value: **en-us**.
    This parameter is optional, but is mandatory for import and export APIs. Available options include **zh-cn** and **en-us**, indicating Chinese and English, respectively.
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --action-id
    required    string    query    Action to be executed. Select an import action based on the imported object.
    Options:
    - import_relation: Import a relationship model (logical entity/physical table).
    - import_dimension: imports dimension tables and fact tables.
    - import_codetable: import lookup table
    - import_datastandard: data import standard
    - import_bizmetric: imports service metrics.
    - import_bizcatalog: imports the BPA.
    - import_atomic: imports atomic metrics.
    - import_derivative: imports derivative indicators.
    - import_compound: Import a compound metric.
    - import_aggregation: Import the summary table.
  --directory_id
    optional    string    query    ID of the target directory. This parameter is optional and takes effect for importing a lookup table (import_datastandard) or data standard (import_datastandard).
  --model_id
    optional    string    query    ID of a relational modeling model. This parameter is mandatory when a model (import_relation) is imported.
  --skip-exist
    optional    boolean    query    Indicates whether to overwrite the existing entity.
  --file
    required    file    formData    The size of the Excel file to be imported must be less than 4 MB, and the number of lines must be less than 3000.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ImportModels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ImportModels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action-id": "value",
    "directory_id": "value",
    "model_id": "value",
    "skip-exist": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ImportModels --cli-profile=profileName --cli-jsonInput=request.json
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
  "data": {}
}
```
### Error response example (HTTP 401)

```json
{
  "data": {}
}
```
### Error response example (HTTP 403)

```json
{
  "data": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
