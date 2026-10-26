# ListOperationalTask

Query the O&M task list.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks`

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
  --time_zone
    optional    string    query    **Parameter Description**:
    Timezone offset. The default is UTC time (offset 0), that is, +0000.
    **Constraints**:
    N/A.
    **Value Range**:
    -2359~+2359
    **Default Value**:
    +0000
  --type
    optional    string    query    **Parameter Description**:
    Task type.
    **Constraints**:
    Only two values are supported.
    **Value Range**:
    Date: One-time task;
    Window: Periodic task;
    **Default Value**:
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListOperationalTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListOperationalTask --skeleton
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
    "limit": 1,
    "offset": 1,
    "time_zone": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListOperationalTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Parameter Description**:
    Total number.
    **Default Value**:
    Greater than or equal to 0.
  data.[N].category
    string    **Parameter Description**:
    Category.
    **Default Value**:
    VacuumFull
  data.[N].description
    string    **Parameter Description**:
    Description.
    **Default Value**:
    N/A.
  data.[N].type
    string    **Parameter Description**:
    Task type.
    **Default Value**:
    Window: Periodic task;
    Date: One-time task;
  data.[N].task_id
    string    **Parameter Description**:
    Task ID.
    **Default Value**:
    N/A.
  data.[N].task_name
    string    **Parameter Description**:
    Task name.
    **Default Value**:
    N/A.
  data.[N].start_time
    string    **Parameter Description**:
    Task start time.
    **Default Value**:
    N/A.
  data.[N].end_time
    string    **Parameter Description**:
    Task end time.
    **Default Value**:
    N/A.
  data.[N].white_list.[N].date_type
    string    **Parameter Description**:
    Date type. For example, if it is executed on the 1st of each month, the value is 1th.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  data.[N].white_list.[N].date_start
    string    **Parameter Description**:
    Start time, for example, 04:00:00.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  data.[N].white_list.[N].date_end
    string    **Parameter Description**:
    End time, for example, 08:00:00.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  data.[N].vacuum_mode
    string    **Parameter Description**:
    Task mode.
    **Default Value**:
    manual: Specify the target;
    auto: Automatic;
  data.[N].vacuum_target
    string    **Parameter Description**:
    Automatic vacuum target.
    **Default Value**:
    user_vacuumfull: VacuumFull of user tables;
    system_vacuum: VacuumFull of system tables;
  data.[N].is_paused
    integer    **Parameter Description**:
    Whether to pause.
    **Default Value**:
    0: No;
    1: Yes;
  data.[N].vacuum_threshold
    string    **Parameter Description**:
    Expansion rate, in percentage.
    **Default Value**:
    N/A.
  data.[N].vacuum_retrieving_space
    string    **Parameter Description**:
    Reclaimable space of the target table.
    **Default Value**:
    N/A.
  data.[N].vacuum_priority.[N].database_name
    string    **Parameter Description**:
    Database name.
    **Default Value**:
    N/A.
  data.[N].vacuum_priority.[N].schema_name
    string    **Parameter Description**:
    Schema name.
    **Default Value**:
    N/A.
  data.[N].vacuum_priority.[N].table_name
    string    **Parameter Description**:
    Table name.
    **Default Value**:
    N/A.
  data.[N].time_zone
    string    **Parameter Description**:
    Timezone information.
    **Default Value**:
    Generally null.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "category": "VacuumFull",
      "description": "desc",
      "end_time": "2026-01-01T00:00:00Z",
      "is_paused": 0,
      "start_time": "2025-12-31T20:00:00Z",
      "task_id": "VacuumFull_68FCLmSTSScb87zWrxEFZ",
      "task_name": "test1",
      "time_zone": null,
      "type": "Window",
      "vacuum_mode": "manual",
      "vacuum_priority": [
        {
          "database_name": null,
          "schema_name": "public",
          "table_name": "a"
        }
      ],
      "vacuum_retrieving_space": "",
      "vacuum_target": "",
      "vacuum_threshold": "",
      "white_list": [
        {
          "date_end": "23:59:59",
          "date_start": "20:00:00",
          "date_type": "31th"
        },
        {
          "date_end": "00:00:00",
          "date_start": "00:00:00",
          "date_type": "1th"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
