# ListScalingActivityLogs

This API is used to query scaling action logs based on search criteria. The results are displayed by page.Search criteria can be the start time, end time, start line number, and number of records.If no search criteria are specified, a maximum of 20 scaling action logs can be queried by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_activity_log/{{scaling_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --end_time
    optional    string    query    Specifies the end time that complies with UTC for querying scaling action logs. The format of the end time is yyyy-MM-ddThh:mm:ssZ.
  --limit
    optional    integer    query    Specifies the number of query records. The default value is 20. The value ranges from 0 to 100.
  --start_number
    optional    integer    query    Specifies the start line number. The default value is 0. The minimum parameter value is 0.
  --start_time
    optional    string    query    Specifies the start time that complies with UTC for querying scaling action logs. The format of the start time is yyyy-MM-ddThh:mm:ssZ.
```

## Examples

1. Run `hcloud AS ListScalingActivityLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListScalingActivityLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "start_number": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud AS ListScalingActivityLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_number
    integer    Specifies the total number of query records.
  start_number
    integer    Specifies the start line number.
  limit
    integer    Specifies the maximum number of resources to be queried.
  scaling_activity_log.[N].status
    string    Specifies the status of the scaling action.
    
    SUCCESS: The scaling action has been performed.
    FAIL: Performing the scaling action failed.
    DOING: The scaling action is being performed.
  scaling_activity_log.[N].start_time
    string    Specifies the start time of the scaling action. The time format must comply with UTC.
  scaling_activity_log.[N].end_time
    string    Specifies the end time of the scaling action. The time format must comply with UTC.
  scaling_activity_log.[N].id
    string    Specifies the scaling action log ID.
  scaling_activity_log.[N].instance_removed_list
    string    Specifies the names of the instances removed from the AS group after the scaling action is complete. The instance names are separated using commas (,).
  scaling_activity_log.[N].instance_deleted_list
    string    Specifies the names of the instances removed and deleted from the AS group after the scaling action is complete. The instance names are separated using commas (,).
  scaling_activity_log.[N].instance_added_list
    string    Specifies the names of the instances added to the AS group after the scaling action is complete. The instance names are separated using commas (,).
  scaling_activity_log.[N].scaling_value
    integer    Specifies the number of added or removed instances in the scaling action.
  scaling_activity_log.[N].description
    string    Specifies the description of the scaling action.
  scaling_activity_log.[N].instance_value
    integer    Specifies the number of instances in the AS group.
  scaling_activity_log.[N].desire_value
    integer    Specifies the expected number of instances for the scaling action.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 20,
  "scaling_activity_log": [
    {
      "description": "string",
      "desire_value": 0,
      "end_time": "string",
      "id": "string",
      "instance_added_list": "string",
      "instance_deleted_list": "string",
      "instance_removed_list": "string",
      "instance_value": 0,
      "scaling_value": 0,
      "start_time": "string",
      "status": "SUCCESS"
    }
  ],
  "start_number": 0,
  "total_number": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
