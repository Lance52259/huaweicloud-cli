# ListTransferTasks

This API is used to query dump tasks.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Name of the stream to be queried
```

## Examples

```bash
hcloud DIS ListTransferTasks --cli-profile=profileName --project_id=value --stream_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_number
    integer    Total number of dump tasks
  quota
    integer    Maximum number of dump tasks that can be created
  tasks.[N].task_name
    string    Name of the dump task
  tasks.[N].state
    string    Dump task status.
    
    - **ERROR**: An error occurs.
    - **STARTING**: The task is starting.
    - **PAUSED**: The task has been stopped.
    - RUNNING: The task is being executed.
    - **DELETE**: The task has been deleted.
    - **ABNORMAL**: The task is abnormal.
  tasks.[N].destination_type
    string    Type of the dump task.
    
    - **OBS**: Data is dumped to OBS.
    - **MRS**: Data is dumped to MRS.
    - **DLI**: Data is dumped to DLI.
    - **CLOUDTABLE**: Data is dumped to CloudTable.
    - **DWS**: Data is dumped to DWS.
  tasks.[N].create_time
    integer    Time when the dump task is created
  tasks.[N].last_transfer_timestamp
    integer    Latest dump time of the dump task
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "create_time": 1606554932552,
      "destination_type": "OBS",
      "last_transfer_timestamp": 1606984428612,
      "state": "RUNNING",
      "task_id": "As805BudhcH1lDs6gbn",
      "task_name": "newtask"
    }
  ],
  "total_number": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
