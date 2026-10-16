# ShowJobMonitorInfo

This API is used to query monitoring metric results of real-time processing integration job subtasks, including runtime metrics such as throughput and latency of each subtask.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/migration/tasks/{{task_id}}/monitor`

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
  --task_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud DataArtsStudio ShowJobMonitorInfo --cli-profile=profileName --project_id=value --workspace=value --task_id=value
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
  job_monitor_info_list.[N].update_time
    integer    Task update time, in milliseconds.
  job_monitor_info_list.[N].node_id
    string    Job source information.
  job_monitor_info_list.[N].consume_position
    string    Job consumption position.
  job_monitor_info_list.[N].origin_position
    string    Start position.
  job_monitor_info_list.[N].running_status
    string    Full and incremental job running status.
    - **INITIALIZING**: Initialization.
    - **BINLOG**: Incremental synchronization.
    - **SNAPSHOT**: Full synchronization.
  job_monitor_info_list.[N].total_task_props
    object    Monitoring metrics aggregated by a single node.
  job_monitor_info_list.[N].task_info.[N].task_id
    string    Flink job ID.
  job_monitor_info_list.[N].task_info.[N].task_props
    object    Real-time task monitoring metrics.
  job_monitor_info_list.[N].snapshot_progress.progress
    string    Overall full synchronization progress.
  job_monitor_info_list.[N].snapshot_progress.database_total
    integer    Total number of databases for full synchronization. For sharded databases and tables, this indicates the number of logical databases.
  job_monitor_info_list.[N].snapshot_progress.database_processed
    integer    Number of databases read during full synchronization. For sharded databases and tables, this indicates the number of logical databases read.
  job_monitor_info_list.[N].snapshot_progress.schema_total
    integer    Total number of schemas for full synchronization. For sharded databases and tables, this indicates the number of schemas.
  job_monitor_info_list.[N].snapshot_progress.schema_processed
    integer    Number of schemas read during full synchronization. For sharded databases and tables, this indicates the number of schemas read.
  job_monitor_info_list.[N].snapshot_progress.table_total
    integer    Total number of tables for full synchronization. For sharded databases and tables, this indicates the number of logical tables.
  job_monitor_info_list.[N].snapshot_progress.table_processed
    integer    Number of tables read during full synchronization. For sharded databases and tables, this indicates the number of logical tables read.
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].progress
    string    Full synchronization progress of a single table.
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].database
    string    Database name or logical database name.
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].table
    string    Table name or logical table name.
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].records_read
    integer    Number of data records read from the table.
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].logic_table
    boolean    Whether it is a logical table.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "job_monitor_info_list": [
    {
      "consume_position": "0",
      "node_id": "source-01",
      "origin_position": "0",
      "running_status": "BINLOG",
      "snapshot_progress": {
        "database_processed": 0,
        "database_total": 1,
        "progress": "90.00",
        "schema_processed": 0,
        "schema_total": 1,
        "table_processed": 9,
        "table_progress": [
          {
            "database": "db1",
            "logic_table": false,
            "progress": "100.00",
            "records_read": 5000,
            "table": "table1"
          }
        ],
        "table_total": 10
      },
      "task_info": [
        {
          "task_id": "c24292b6-b778-486a-8976-21c4f44f75ef",
          "task_props": {
            "numRecordsIn": 10000,
            "numRecordsOut": 9980
          }
        }
      ],
      "total_task_props": {
        "numRecordsIn": 10000,
        "numRecordsOut": 9980
      },
      "update_time": 1516952770835
    }
  ],
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DMR.00002",
  "error_msg": "Job does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
