# ListHpcCacheTasks

This API is used to list import and export tasks.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/{{share_id}}/hpc-cache/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --end_time
    optional    string    query    end_time
  --limit
    optional    integer    query    Limit. The default value is **1000**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --start_time
    optional    string    query    start_time
  --status
    optional    string    query    Task status
  --type
    optional    string    query    Task type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo ListHpcCacheTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo ListHpcCacheTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "share_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo ListHpcCacheTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].task_id
    string    Task ID
  tasks.[N].type
    string    Task type
  tasks.[N].status
    string    Task status
  tasks.[N].src_target
    string    Name of the interworking directory
  tasks.[N].src_prefix
    string    Source path prefix specified in an import or export task
  tasks.[N].dest_target
    string    Keep it the same as **src_target**.
  tasks.[N].dest_prefix
    string    Keep it the same as **src_prefix**.
  tasks.[N].start_time
    string    Task start time
  tasks.[N].end_time
    string    Task end time
  tasks.[N].message
    string    Task execution results
  count
    integer    Number of tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "tasks": [
    {
      "dest_prefix": "input/datasets/",
      "dest_target": "sfs-link-directory",
      "end_time": "",
      "message": "",
      "src_prefix": "input/datasets/",
      "src_target": "sfs-link-directory",
      "start_time": "2023-09-02T15:04:05",
      "status": "DOING",
      "task_id": "7bd2a9b6-xxxx-4605-xxxx-512d636001b0",
      "type": "import"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
