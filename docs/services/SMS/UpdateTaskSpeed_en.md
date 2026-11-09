# UpdateTaskSpeed

This API is called by the Agent installed on source servers during migration to report the migration progress and speed to SMS.
You do not need to make calls to this API.

- Service: SMS (SMS)
- API Version: v3
- Request: `PUT /v3/tasks/{{task_id}}/progress`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    The migration task ID.
  --process_trace
    required    string    body    The detailed progress of the migration or synchronization.
  --progress
    required    integer    body    The progress of the subtask, in percentage.
  --replicatesize
    required    integer    body    The amount of data replicated in the subtask, in bytes.
  --subtask_name
    required    string    body    The name of the subtask whose progress is being reported. Options:
    **CREATE_CLOUD_SERVER**
    **SSL_CONFIG**
    **ATTACH_AGENT_IMAGE**
    **DETTACH_AGENT_IMAGE**
    **FORMAT_DISK_LINUX**
    **FORMAT_DISK_LINUX_FILE**
    **FORMAT_DISK_LINUX_BLOCK**
    **FORMAT_DISK_WINDOWS**
    **MIGRATE_LINUX_FILE**
    **MIGRATE_LINUX_BLOCK**
    **MIGRATE_WINDOWS_BLOCK**
    **CLONE_VM**
    **SYNC_LINUX_FILE**
    **SYNC_LINUX_BLOCK**
    **SYNC_WINDOWS_BLOCK**
    **CONFIGURE_LINUX**
    **CONFIGURE_LINUX_BLOCK**
    **CONFIGURE_LINUX_FILE**
    **CONFIGURE_WINDOWS**
  --totalsize
    required    integer    body    The total amount of data to be migrated in the subtask.
  --agent_cpu_usage
    optional    number    body    The CPU usage of the Agent. The value ranges from 0 to 100, in percentage.
  --agent_disk_io
    optional    number    body    The disk I/O of the Agent, in Mbit/s.
  --agent_mem_usage
    optional    number    body    The memory usage of the Agent, in MB.
  --agent_time
    optional    string    body    The current local time of the source server, which is used for overspeed detection. The speed limits can be configured by time period.
  --compress_rate
    optional    number    body    The file compression rate.
  --migrate_speed
    optional    number    body    The migration rate, in Mbit/s.
  --need_migration_test
    optional    boolean    body    Indicates whether migration drilling is enabled.
  --remain_time
    optional    integer    body    The remaining time.
  --total_cpu_usage
    optional    number    body    The CPU usage of the server. The value ranges from 0 to 100, in percentage.
  --total_disk_io
    optional    number    body    The disk I/O of the server, in Mbit/s.
  --total_mem_usage
    optional    number    body    The memory usage of the server, in MB.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UpdateTaskSpeed --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateTaskSpeed --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_cpu_usage": 10,
    "agent_disk_io": 100,
    "agent_mem_usage": 100,
    "agent_time": "2024-09-20T15:30:00",
    "compress_rate": 0,
    "migrate_speed": 0,
    "need_migration_test": true,
    "process_trace": "string",
    "progress": 0,
    "remain_time": 0,
    "replicatesize": 0,
    "subtask_name": "CREATE_CLOUD_SERVER",
    "total_cpu_usage": 50,
    "total_disk_io": 1000,
    "total_mem_usage": 500,
    "totalsize": 0
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UpdateTaskSpeed --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    The migration progress and speed were reported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
