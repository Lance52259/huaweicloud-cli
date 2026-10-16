# ListGroupScheduledTasks

This API is used to query AS scheduled tasks based on search criteria. The results are displayed by page. Currently, the Search criteria only supports  scaling group id. If no search criteria are specified, a maximum of 20 AS  scheduled tasks for all AS group can be queried for a tenant by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling-groups/{{scaling_group_id}}/scheduled-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    -
  --limit
    optional    integer    query    Specifies count limit for query result.
  --marker
    optional    string    query    Specifies page marker for query.
```

## Examples

```bash
hcloud AS ListGroupScheduledTasks --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    Specifies the marker of next page.
  scheduled_tasks.[N].task_id
    string    Specifies the AS scheduled task ID.
  scheduled_tasks.[N].scaling_group_id
    string    Specifies the AS group ID.
  scheduled_tasks.[N].name
    string    Specifies the AS scheduled task name.
  scheduled_tasks.[N].scheduled_policy.start_time
    string    Specifies the start time of the scaling action triggered periodically. The time format complies with UTC. The default value is the local time. The time format is yyyy-MM-ddTHH:mmZ.
  scheduled_tasks.[N].scheduled_policy.end_time
    string    Specifies the end time of the scaling action triggered periodically. The time format complies with UTC.  When the scaling action is triggered periodically, the end time cannot be earlier than the current and start time. The time format is yyyy-MM-ddTHH:mmZ.
  scheduled_tasks.[N].scheduled_policy.launch_time
    string    Specifies the time when the scaling action is triggered. The time format complies with UTC. If recurrence_type is empty or null, the time format is yyyy-MM-ddTHH:mmZ. If recurrence_type is not empty, the time format is HH:mm.
  scheduled_tasks.[N].scheduled_policy.recurrence_type
    string    'Specifies the periodic triggering type. DAILY: indicates that the scaling action is triggered once a day. WEEKLY: indicates that the scaling action is triggered once a week. MONTHLY: indicates that the scaling action is triggered once a month.'
  scheduled_tasks.[N].scheduled_policy.recurrence_value
    string    Specifies the day when a periodic scaling action is triggered. If recurrence_type is set to DAILY, the value is null, indicating that the scaling action is triggered once a day. If recurrence_type is set to WEEKLY, the value ranges from 1 (Sunday) to 7 (Saturday). The digits refer to dates in each week and separated by a comma, such as 1,3,5. If recurrence_type is set to MONTHLY, the value ranges from 1 to 31. The digits refer to the dates in each month and separated by a comma, such as 1,10,13,28.
  scheduled_tasks.[N].instance_number.max
    integer    Specifies the maximum of instances for AS group. NOTE: At least one of the max and min is required.  If both max and min are specified, the min value  should be less than or equal to the max value.
  scheduled_tasks.[N].instance_number.min
    integer    Specifies the minimum of instances for AS group. NOTE: At least one of the max and min is required.  If both max and min are specified, the min value  should be less than or equal to the max value.
  scheduled_tasks.[N].instance_number.desire
    integer    -
  scheduled_tasks.[N].create_time
    string    Specifies the time when an AS scheduled task was created. The time format complies with UTC.
  scheduled_tasks.[N].tenant_id
    string    -
  scheduled_tasks.[N].domain_id
    string    -
  scheduled_tasks.[N].update_time
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "next_marker": "xxxx"
  },
  "scheduled_tasks": [
    {
      "instance_number": {
        "max": 10
      },
      "name": "task_01",
      "scaling_group_id": "e5d27f5c-dd76-4a61-b4bc-a67c5686719a",
      "scheduled_policy": {
        "end_time": "2016-02-08T17:31Z",
        "launch_time": "16:00",
        "recurrence_type": "Daily",
        "start_time": "2016-01-08T17:31Z"
      },
      "status": "INSERVICE",
      "task_id": "fd7d63ce-8f5c-443e-b9a0-bef9386b23b3"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
