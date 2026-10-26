# ListFsTasks

This API is used to obtain the asynchronous tasks of a file system. Only tasks for querying directory usage can be obtained. Such tasks are also referred to as DU tasks. The value of **feature** in the API request path is **dir-usage**.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/{{feature}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --feature
    required    string    path    Task type. For example, the value for DU tasks is **dir-usage**.
  --share_id
    required    string    path    File system ID
  --limit
    optional    integer    query    Limit. The value must be a positive integer. The default value is **20** and the maximum value is **100**.
  --marker
    optional    string    query    Marker. The value is the task ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo ListFsTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo ListFsTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "feature": "value",
    "project_id": "value",
    "share_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo ListFsTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].task_id
    string    Task ID
  tasks.[N].status
    string    Task status, which can be **SUCCESS**, **DOING**, or **FAIL**.
  tasks.[N].dir_usage.path
    string    Valid full path of a directory in the file system
  tasks.[N].dir_usage.used_capacity
    integer    Used capacity, in byte
  tasks.[N].dir_usage.file_count.dir
    integer    Number of directories
  tasks.[N].dir_usage.file_count.regular
    integer    Number of common files
  tasks.[N].dir_usage.file_count.pipe
    integer    Number of pipe files
  tasks.[N].dir_usage.file_count.char
    integer    Number of character devices
  tasks.[N].dir_usage.file_count.block
    integer    Number of block devices
  tasks.[N].dir_usage.file_count.socket
    integer    Number of sockets
  tasks.[N].dir_usage.file_count.symlink
    integer    Number of symbolic links
  tasks.[N].dir_usage.message
    string    Error message
  tasks.[N].begin_time
    string    Task start time in UTC format, for example, **2006-01-02 15:04:05**
  tasks.[N].end_time
    string    Task end time in UTC format, for example, **2006-01-02 15:04:06**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "begin_time": "2023-03-01 11:46:01",
      "dir_usage": {
        "file_count": {
          "block": 0,
          "char": 0,
          "dir": 0,
          "pipe": 0,
          "regular": 0,
          "socket": 0,
          "symlink": 0
        },
        "message": "",
        "path": "/path",
        "used_capacity": 0
      },
      "end_time": "2023-03-01 11:46:01",
      "status": "SUCCESS",
      "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0123",
  "errMsg": "feature invalid"
}
```
### Error response example (HTTP 404)

```json
{
  "errCode": "SFS.TURBO.0124",
  "errMsg": "task_id not found"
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
