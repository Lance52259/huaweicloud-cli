# UpdateOperationalTask

Modify a scheduling task.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cluster/{{cluster_id}}/operational-tasks/{{task_id}}`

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
  --task_id
    required    string    path    **Parameter Description**:
    Task ID. You can query all tasks through the task list API first.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --category
    optional    string    body    **Parameter Description**:
    Category information.
    **Default Value**:
    Vacuum
  --description
    optional    string    body    **Parameter Description**:
    Description.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --end_time
    optional    string    body    **Parameter Description**:
    End time.
    **Constraints**:
    N/A.
    **Value Range**:
    Not null.
    **Default Value**:
    N/A.
  --priority.[N].database_name
    optional    string    body    **Parameter Description**:
    Database name.
    **Default Value**:
    N/A.
  --priority.[N].schema_name
    optional    string    body    **Parameter Description**:
    Schema name.
    **Default Value**:
    N/A.
  --priority.[N].table_name
    optional    string    body    **Parameter Description**:
    Table name.
    **Default Value**:
    N/A.
  --start_time
    optional    string    body    **Parameter Description**:
    Start time.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --task_name
    optional    string    body    **Parameter Description**:
    Task name.
    **Constraints**:
    N/A.
    **Value Range**:
    Not null.
    **Default Value**:
    N/A.
  --time_zone
    optional    string    body    **Parameter Description**:
    Timezone offset information.
    **Constraints**:
    N/A.
    **Value Range**:
    -2659~+2459
    **Default Value**:
    N/A.
  --type
    optional    string    body    **Parameter Description**:
    Task type.
    **Constraints**:
    N/A.
    **Value Range**:
    Date: One-time task;
    Window: Periodic task;
    **Default Value**:
    N/A.
  --vacuum_mode
    optional    string    body    **Parameter Description**:
    Task mode.
    **Constraints**:
    N/A.
    **Value Range**:
    Not null.
    **Default Value**:
    N/A.
  --vacuum_priority
    optional    string    body    **Parameter Description**:
    Priority.
    **Constraints**:
    N/A.
    **Value Range**:
    Not null.
    **Default Value**:
    N/A.
  --vacuum_retrieving_space
    optional    string    body    **Parameter Description**:
    Reclaimable space of the target table.
    **Constraints**:
    N/A.
    **Value Range**:
    Not null.
    **Default Value**:
    N/A.
  --vacuum_target
    optional    string    body    **Parameter Description**:
    Automatic vacuum target.
    **Constraints**:
    N/A.
    **Value Range**:
    user_vacuumfull: VacuumFull of user tables;
    system_vacuum: VacuumFull of system tables;
    **Default Value**:
    N/A.
  --vacuum_threshold
    optional    string    body    **Parameter Description**:
    Expansion rate, in percentage.
    **Constraints**:
    N/A.
    **Value Range**:
    It is recommended to set it to the current cluster space usage plus 10%, and the maximum value should not exceed 80%.
    **Default Value**:
    N/A.
  --white_list.[N].date_end
    optional    string    body    **Parameter Description**:
    End time, for example, 08:00:00.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --white_list.[N].date_start
    optional    string    body    **Parameter Description**:
    Start time, for example, 04:00:00.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --white_list.[N].date_type
    optional    string    body    **Parameter Description**:
    Date type. For example, if it is executed on the 1st of each month, the value is 1th.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS UpdateOperationalTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS UpdateOperationalTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "string",
    "description": "string",
    "end_time": "string",
    "priority": [
      {
        "database_name": "string",
        "schema_name": "string",
        "table_name": "string"
      }
    ],
    "start_time": "string",
    "task_name": "string",
    "time_zone": "string",
    "type": "string",
    "vacuum_mode": "string",
    "vacuum_priority": "string",
    "vacuum_retrieving_space": "string",
    "vacuum_target": "string",
    "vacuum_threshold": "string",
    "white_list": [
      {
        "date_end": "string",
        "date_start": "string",
        "date_type": "string"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS UpdateOperationalTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
