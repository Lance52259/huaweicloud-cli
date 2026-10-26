# ListOperationalTaskDetail

Obtain the execution information of O&M tasks.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --category
    optional    string    query    **Parameter Description**:
    Offset, which starts from 0 and equals the page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    VacuumFull
    **Default Value**:
    VacuumFull
  --end_time
    optional    string    query    **Parameter Description**:
    End date.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --limit
    optional    integer    query    **Parameter Description**:
    Number of records on each page.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    100
  --offset
    optional    integer    query    **Parameter Description**:
    Offset, which starts from 0 and equals the page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0
    **Default Value**:
    0
  --start_time
    optional    string    query    **Parameter Description**:
    Start date.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --status
    optional    string    query    **Parameter Description**:
    Status.
    **Constraints**:
    N/A.
    **Value Range**:
    running、waiting、finished、canceled
    **Default Value**:
    N/A.
  --task_id
    optional    string    query    **Parameter Description**:
    Offset, which starts from 0 and equals the page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListOperationalTaskDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListOperationalTaskDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListOperationalTaskDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].task_id
    string    **Parameter Description**:
    Task ID.
    **Default Value**:
    N/A.
  data.[N].task_dead_line
    string    **Parameter Description**:
    Task deadline.
    **Default Value**:
    N/A.
  data.[N].category
    string    **Parameter Description**:
    Category information.
    **Default Value**:
    VacuumFull
  data.[N].status
    string    **Parameter Description**:
    Status.
    **Default Value**:
    N/A.
  data.[N].time_left
    string    **Parameter Description**:
    Remaining time.
    **Default Value**:
    N/A.
  data.[N].start_time
    string    **Parameter Description**:
    Start time.
    **Default Value**:
    N/A.
  data.[N].end_time
    string    **Parameter Description**:
    End time.
    **Default Value**:
    N/A.
  data.[N].finished_percentage
    string    **Parameter Description**:
    Completion percentage.
    **Default Value**:
    N/A.
  data.[N].vacuumed_space
    string    **Parameter Description**:
    Task ID.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_running_info.[N].database_name
    string    **Parameter Description**:
    Database name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_running_info.[N].schema_name
    string    **Parameter Description**:
    Schema name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_running_info.[N].table_name
    string    **Parameter Description**:
    Table name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_waiting_info.[N].database_name
    string    **Parameter Description**:
    Database name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_waiting_info.[N].schema_name
    string    **Parameter Description**:
    Schema name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_waiting_info.[N].table_name
    string    **Parameter Description**:
    Table name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_finished_info.[N].database_name
    string    **Parameter Description**:
    Database name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_finished_info.[N].schema_name
    string    **Parameter Description**:
    Schema name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_finished_info.[N].table_name
    string    **Parameter Description**:
    Table name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_canceled_info.[N].database_name
    string    **Parameter Description**:
    Database name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_canceled_info.[N].schema_name
    string    **Parameter Description**:
    Schema name.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_info.vacuum_canceled_info.[N].table_name
    string    **Parameter Description**:
    Table name.
    **Default Value**:
    N/A.
  data.[N].vacuum_info.[N]
    array<object>    **Parameter Description**:
    Vacuum information.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_num_info.waiting_num
    integer    **Parameter Description**:
    Number of waiting tables.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_num_info.running_num
    integer    **Parameter Description**:
    Number of running tables.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_num_info.finished_num
    integer    **Parameter Description**:
    Number of completed tables.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_num_info.canceled_num
    integer    **Parameter Description**:
    Number of canceled tables.
    **Default Value**:
    N/A.
  data.[N].table_vacuum_num_info.total_num
    integer    **Parameter Description**:
    Total number.
    **Default Value**:
    N/A.
  count
    integer    **Parameter Description**:
    Total number.
    **Default Value**:
    0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "category": "VacuumFull",
      "end_time": "2026-01-08T09:00:42Z",
      "finished_percentage": "0",
      "start_time": "2026-01-07T09:00:42Z",
      "status": "Waiting",
      "table_vacuum_info": {
        "vacuum_canceled_info": [],
        "vacuum_finished_info": [],
        "vacuum_running_info": [],
        "vacuum_waiting_info": []
      },
      "table_vacuum_num_info": {
        "canceled_num": 0,
        "finished_num": 0,
        "running_num": 0,
        "waiting_num": 0
      },
      "task_dead_line": "2026-01-07 09:00:42,2026-01-08 09:00:42",
      "task_id": "VacuumFull_h5dUUB0XA2PYQ0I1xg7cvP",
      "time_left": "16h 0m 33s",
      "vacuum_info": [],
      "vacuumed_space": "0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
