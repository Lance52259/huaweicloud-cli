# ListScheduleEvents

Query event list

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/schedule-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    **Description**:
    
    Event ID.
    
    **Limitations**:
    
    None.
  --instance_id
    optional    string    query    **Description**:
    
    Instance ID.
    
    **Limitations**:
    
    None.
  --level
    optional    string    query    **Description**:
    
    Event level
    
    **Limitations**:
    
    None.
    
    **Range**:
    
    CRITICAL Critical; MAJOR Major; MINOR Minor; INFO Informational.
  --limit
    optional    integer    query    **Description**:
    
    Number of records to query. Default is 10, cannot be negative, minimum value is 1, maximum value is 100.
    
    **Limitations**:
    
    None.
    
    **Range**:
    
    None
    
    **Default Value**:
    
    10
  --offset
    optional    integer    query    **Description**:
    
    Index position, offset. Start querying from the data after offset records, default is 0 (offset 0 means start from the first record), must be a number, cannot be negative.
    
    **Limitations**:
    
    None.
    
    **Range**:
    
    None
    
    **Default Value**:
    
    0
  --order
    optional    string    query    **Description**:
    
    Sort order
    
    **Limitations**:
    
    None.
    
    **Range**:
    
    DESC Descending; ASC Ascending
    
     **Default Value**:
    
    DESC Descending
  --sort_field
    optional    string    query    **Description**:
    
    Sort field, supports planned_execution_time, created_time, latest_execution_time.
    
    **Limitations**:
    
    None.
  --status
    optional    string    query    **Description**:
    
    Event status
    
    **Limitations**:
    
    None.
    
    **Range**:
    
    Enum values: WAITING Waiting; INQUIRING Pending Authorization; SCHEDULED Pending Execution; EXECUTING Executing; COMPLETED Completed; FAILED Failed; CANCELED Canceled.
  --type
    optional    string    query    **Description**:
    
    Event type
    
    **Limitations**:
    
    None.
    
    **Range**:
    
    Enum values: RESTAT_NODE Restart Instance Node.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListScheduleEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListScheduleEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "instance_id": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_field": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "created_time": "2024-06-30T09:04:35+0800",
      "db_type": "postgresql",
      "execute_time": "",
      "execution_time_window": {
        "end_time": "2024-06-30T24:00:00+0800",
        "planned_execution_time": "2024-06-30T23:00:00+0800",
        "start_time": "2024-06-30T22:00:00+0800"
      },
      "id": "created_time",
      "impact": "Instance Intermittent Disconnection",
      "instance_name": "TestInstance",
      "latest_execution_time": "",
      "level": "MAJOR",
      "reason": "ECS_RESTART",
      "status": "INQUIRING",
      "type": "RESTAT_NODE",
      "update_time": "2024-06-30T09:04:35+0800"
    }
  ],
  "executing_count": 0,
  "failed_count": 0,
  "inquiring_count": 1,
  "schedule_count": 0,
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
