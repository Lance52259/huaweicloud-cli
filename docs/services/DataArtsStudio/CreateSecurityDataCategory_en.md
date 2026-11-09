# CreateSecurityDataCategory

This API is used to create a data classification.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/data-category`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --category_name
    required    string    body    Data classification name
  --description
    optional    string    body    Data classification description
  --parent_id
    optional    string    body    ID of the parent data classification, which can be obtained through the API for querying the data classification list. The ID of the parent data classification of the outermost data classification is **-1**. The default value is **-1**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateSecurityDataCategory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateSecurityDataCategory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category_name": "string",
    "description": "string",
    "parent_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateSecurityDataCategory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  category_id
    string    Data classification ID
  category_name
    string    Data classification name
  description
    string    Data classification description
  category_level
    integer    Data classification level
  root_id
    string    Root node of the classification tree
  parent_id
    string    Parent classification node
  category_path
    string    Classification tree path
  create_by
    string    Creator
  create_time
    integer    Creation time
  update_by
    string    Updater
  update_time
    integer    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category_id": "test_id",
  "category_level": 0,
  "category_name": "category_1",
  "category_path": "category_1",
  "create_by": "test_user_name",
  "create_time": 1716605035984,
  "description": "",
  "parent_id": -1,
  "root_id": "test_id",
  "update_by": null,
  "update_time": null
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
