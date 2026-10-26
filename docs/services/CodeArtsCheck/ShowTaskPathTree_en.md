# ShowTaskPathTree

Obtains the directory tree of a task.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks/{{task_id}}/listpathtree`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
  --current_path
    optional    string    query    Directory or file path.
  --limit
    optional    integer    query    Number of records displayed on each page (max: 1,000).
  --offset
    optional    integer    query    Offset for pagination.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck ShowTaskPathTree --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck ShowTaskPathTree --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "current_path": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck ShowTaskPathTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  info.[N].file_name
    string    Directory or file name.
  info.[N].file_path
    string    Directory or file path.
  info.[N].is_leaf
    boolean    Whether this is a leaf node. The options are **true** (yes) and **false** (no).
  info.[N].checkbox_status
    string    Shielding status. The value can be **unchecked** (unshielded), **all** (all shielded), or **half** (half shielded).
  total
    integer    Quantity.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "info": [
    {
      "checkbox_status": "unchecked",
      "file_name": ".LAST_RELEASE",
      "file_path": ".LAST_RELEASE",
      "is_leaf": true
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "Network busy. Try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "Network busy. Try again later."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
