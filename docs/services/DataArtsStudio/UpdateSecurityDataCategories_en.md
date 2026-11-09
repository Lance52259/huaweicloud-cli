# UpdateSecurityDataCategories

This API is used to modify a data classification.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/security/data-category/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --id
    required    string    path    Data classification ID
  --category_name
    required    string    body    Classification name
  --description
    optional    string    body    Classification description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateSecurityDataCategories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateSecurityDataCategories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category_name": "string",
    "description": "string"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateSecurityDataCategories --cli-profile=profileName --cli-jsonInput=request.json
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
  "create_time": 1716630387918,
  "description": "description",
  "parent_id": "-1",
  "root_id": "test_category_id",
  "update_by": "test_user_name",
  "update_time": 1716631194255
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
