# ShowFsTask

This API is used to obtain details about a file system asynchronous task. Only tasks for querying directory usage can be obtained. Such tasks are also referred to as DU tasks. The value of **feature** in the API request path is **dir-usage**.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/{{feature}}/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --feature
    required    string    path    Task type. For example, the value for DU tasks is **dir-usage**.
  --share_id
    required    string    path    File system ID
  --task_id
    required    string    path    Task ID
```

## Examples

```bash
hcloud SFSTurbo ShowFsTask --cli-profile=profileName --project_id=value --feature=value --share_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID
  status
    string    Task status, which can be **SUCCESS**, **DOING**, or **FAIL**.
  dir_usage.path
    string    Valid full path of a directory in the file system
  dir_usage.used_capacity
    integer    Used capacity, in byte
  dir_usage.file_count.dir
    integer    Number of directories
  dir_usage.file_count.regular
    integer    Number of common files
  dir_usage.file_count.pipe
    integer    Number of pipe files
  dir_usage.file_count.char
    integer    Number of character devices
  dir_usage.file_count.block
    integer    Number of block devices
  dir_usage.file_count.socket
    integer    Number of sockets
  dir_usage.file_count.symlink
    integer    Number of symbolic links
  dir_usage.message
    string    Error message
  begin_time
    string    Task start time in UTC format, for example, **2006-01-02 15:04:05**
  end_time
    string    Task end time in UTC format, for example, **2006-01-02 15:04:06**
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
