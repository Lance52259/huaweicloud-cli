# ShowRealTimeJobDetails

This API is used to query detailed monitoring information about real-time jobs, including job status, engine version, tracking URL, and details of each subtask.
This API only supports real-time jobs of the OneClickCDC type.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/real-time-jobs/{{job_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --job_name
    required    string    path    Job name.
```

## Examples

```bash
hcloud DataArtsStudio ShowRealTimeJobDetails --cli-profile=profileName --project_id=value --workspace=value --job_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed successfully. The value **true** indicates that the request is executed successfully.
  message
    string    System prompt. This parameter may be empty when the request is executed successfully.
  job_id
    string    Job ID.
  state
    string    Job status. Options:
    - **EXCEPTION**: Abnormal.
    - **STOPPING**: Stopping.
    - **SUBMITTING**: Submitting.
    - **RUNNING**: Running.
    - **STOPPED**: Stopped.
    - **SUCCESS**: Successful.
  migration_type
    string    Job migration type. Options:
    - **INCREMENTAL_DATA**: Incremental data.
    - **HISTORY_DATA**: Historical data.
  startup_timestamp
    string    Time position at which an INCREMENTAL_DATA job starts.
  job_engine_version
    string    Engine version used when running the job.
  cluster_engine_version
    string    Engine version of the resource group associated with the job.
  cluster_type
    string    Resource group type.
  tracking_url
    string    MRS Flink job tracking URL.
  metric_info
    string    Job metric information.
  task_details.[N].task_id
    string    Integration task ID.
  task_details.[N].task_name
    string    Task name. The length ranges from 0 to 57 characters.
  task_details.[N].monitor_report_id
    string    Data development job ID.
  task_details.[N].task_type
    string    Task type. Options:
    - **FLINK**: Flink type.
    - **SPARK**: Spark type.
    - **DRS**: DRS type.
  task_details.[N].running_status
    string    Job execution status. Options:
    - **INITIALIZING**: Initializing.
    - **SNAPSHOT**: Full synchronization phase.
    - **BINLOG**: Incremental synchronization phase.
  task_details.[N].external_job_id
    string    Compute job ID, which is the job ID executed by DLI/CCE/DRS.
  task_details.[N].source_type
    string    Source type.
  task_details.[N].target_type
    string    Destination type.
  task_details.[N].tracking_url
    string    MRS Flink job tracking URL.
  task_details.[N].state
    string    Task status. Options:
    - **EXCEPTION**: Abnormal.
    - **STOPPING**: Stopping.
    - **SUBMITTING**: Submitting.
    - **RUNNING**: Running.
    - **STOPPED**: Stopped.
    - **SUCCESS**: Successful.
  task_details.[N].error_msg
    string    Error message.
  task_details.[N].create_time
    integer    Task creation time, in milliseconds.
  task_details.[N].update_time
    integer    Task update time, in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_engine_version": "23.12.0",
  "cluster_type": "MRS",
  "is_success": true,
  "job_engine_version": "23.12.0",
  "job_id": "36da30dc-b1ea-4f9d-96e1-ddfec9098695",
  "message": "",
  "metric_info": "{\"numRecordsIn\":\"1000\",\"numRecordsOut\":\"980\"}",
  "migration_type": "INCREMENTAL_DATA",
  "startup_timestamp": "1701934124000",
  "state": "RUNNING",
  "task_details": [
    {
      "create_time": 1516952770835,
      "error_msg": "",
      "external_job_id": "4ac07bd4-850b-4c91-be30-6659cc71ce66",
      "monitor_report_id": "123456",
      "running_status": "BINLOG",
      "source_type": "mysql",
      "state": "RUNNING",
      "target_type": "kafka",
      "task_id": "36da30dc-b1ea-4f9d-96e1-ddfec9098695",
      "task_name": "DM_36da30dc-b1ea-4f9d-96e1-ddfec9098695",
      "task_type": "FLINK",
      "tracking_url": "https://192.168.0.2/xxxx/application_1",
      "update_time": 1516952770835
    }
  ],
  "tracking_url": "https://192.168.0.2/xxxx/application_1"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.30100",
  "error_msg": "Job [my_realtime_job] does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
