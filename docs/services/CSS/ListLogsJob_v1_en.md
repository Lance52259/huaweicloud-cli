# ListLogsJob

This API is used to query the job list in the logs of a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
  --limit
    optional    integer    query    Number of task to be queried. The default value is 10, indicating that the information about 10 tasks is queried at a time.
  --offset
    optional    integer    query    The start value of the query. The default value is 1, indicating that the query starts from the first task.
```

## Examples

```bash
hcloud CSS ListLogsJob/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  clusterLogRecord.[N].id
    string    Log task ID, which is generated based on the system UUID.
  clusterLogRecord.[N].clusterId
    string    Cluster ID.
  clusterLogRecord.[N].createAt
    string    Creation time. Format: Unix timestamp.
  clusterLogRecord.[N].logPath
    string    Storage path of backed up logs in the OBS bucket.
  clusterLogRecord.[N].status
    string    Task status
    - **RUNNING**: The line is being backed up.
    - **SUCCESS**: The backup succeeded.
    - **FAIL**: The backup failed.
  clusterLogRecord.[N].finishedAt
    integer    End time. If the creation has not been completed, the end time is **null**. Format: Unix timestamp.
  clusterLogRecord.[N].jobTypes
    string    Task type.
    - **Manual**: Manual backup.
    - **Auto**: Automatic backup.
  clusterLogRecord.[N].failedMsg
    string    Error information. If the task did not fail, the value of this parameter is **null**.
  clusterLogRecord.[N].jobId
    string    Task ID.
  totalSize
    integer    **Parameter Explanation**：
    Total number of logs.
    **Range of values**：
    Not involved
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clusterLogRecord": [
    {
      "clusterId": "4213d908-f5dc-4633-8401-cfd7175fca0c",
      "createAt": 1656042837000,
      "failedMsg": null,
      "finishedAt": null,
      "id": "d455a541-597e-4846-a6be-baad0ea361b1",
      "jobId": "2c9080df7c171342017c5e0884f8011c",
      "jobTypes": "Manual",
      "logPath": "css-backup-1610678043608/css/log",
      "status": "RUNNING"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
