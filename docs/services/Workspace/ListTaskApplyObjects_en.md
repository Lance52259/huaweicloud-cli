# ListTaskApplyObjects

Lists application objects of a specified task by page.
- Fuzzy match by application object name is supported.
- Exact match by task ID is supported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/upgrade-task/{{task_id}}/apply-objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID (exact query).
  --limit
    optional    integer    query    Number of records on each page. The default value is **10**, and the maximum value is **100**.
  --object_name
    optional    string    query    Application object name (fuzzy search is supported).
  --offset
    optional    integer    query    Offset. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListTaskApplyObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListTaskApplyObjects --skeleton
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
    "limit": 1,
    "object_name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListTaskApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total quantity.
  apply_objects.[N].object_id
    string    Object ID.
  apply_objects.[N].object_type
    string    Object type.
  apply_objects.[N].object_name
    string    Object name.
  apply_objects.[N].object_extra_id
    string    Object desktop ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apply_objects": [
    {
      "object_extra_id": "desktop-id-001",
      "object_id": "desktop-001",
      "object_name": "Test Desktop 1",
      "object_type": "DESKTOP"
    }
  ],
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
