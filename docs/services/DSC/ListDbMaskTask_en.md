# ListDbMaskTask

This API is used to query the data masking task execution list.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sdg/server/mask/dbs/templates/{{template_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    Template ID
  --limit
    optional    integer    query    Page limit
  --offset
    optional    integer    query    Page number
  --workspace_id
    optional    string    query    Workspace ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC ListDbMaskTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ListDbMaskTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "template_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC ListDbMaskTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].db_type
    string    Database type
  tasks.[N].end_time
    integer    Task end time
  tasks.[N].execute_line
    integer    Number of executed rows
  tasks.[N].id
    string    Task ID
  tasks.[N].progress
    integer    Progress
  tasks.[N].run_status
    string    Task status
  tasks.[N].start_time
    integer    Task start time
  tasks.[N].task_template_id
    string    Task template ID
  tasks.[N].type
    string    Task type
  total
    integer    Total number of masking tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "db_type": "MySQL",
      "end_time": 1658717568622,
      "execute_line": 100000,
      "id": "xxxxxxxxxxxx",
      "progress": 100,
      "run_status": "FINISHED",
      "start_time": 1658717544469,
      "task_template_id": "xxxxxxxxxxxx",
      "type": "MANUAL"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
