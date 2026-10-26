# ListFactorySearchBaselineInstances

Query the list of baseline instances.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/aiops/{{instance_id}}/baselineinstance`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --instance_id
    required    string    path    DataArts Studio InstanceId.
  --workspace_id
    required    string    query    workspace id.
  --baseline_name
    optional    string    query    baseline name.
  --end_time
    optional    integer    query    The termination timestamp, used to retrieve the commitment time of the baseline task instance, in milliseconds. The default is 23:59:59 of the current day. When start_time has a value, this value cannot be empty, and the maximum query range is 180 days.
  --finish_status
    optional    string    query    Status include UNFINISH and FINISH, default query for all statuses.
  --limit
    optional    integer    query    Return results in pages, specifying the maximum number of records per page. Range: [1,100]
    default: 10
  --offset
    optional    integer    query    The number of pages in the paged list, with a default value of 1. The value range is greater than or equal to 1.
  --order_by
    optional    string    query    Sorting rules, for example, "start_time_ms asc", indicate sorting in ascending order according to the start time. The following values are available:
    - start_time_ms asc: Sort by start time in ascending order.
    - start_time_ms desc: Descending order by start time.
    - end_time_ms asc: in ascending order of end time.
    - end_time_ms desc: Descending order by end time.
    Default is not sorted.
  --owner_name
    optional    string    query    owner name.
  --priority
    optional    integer    query    Priority, with values of 1/2/3/4/5. By default, all priorities are queried. When querying priorities 1/2/3 simultaneously, the sample is as follows, priority=1&priority=2&priority=3
  --start_time
    optional    integer    query    Start timestamp, used to retrieve the committed time of the baseline task instance, in milliseconds. The default is 0:00:00 of the current day. When end_time has a value, this value cannot be empty.
  --status
    optional    string    query    status:
    - ERROR: ERROR
    - SAFE: SAFE
    - DANGEROUS: Warning
    - OVER: Broken wire
    The default setting is to query all statuses.
  --type
    optional    string    query    Baseline type, DAY baseline, HOUR baseline, default to query all baseline types.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListFactorySearchBaselineInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactorySearchBaselineInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "baseline_name": "value",
    "end_time": 1,
    "finish_status": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "owner_name": "value",
    "priority": 1,
    "start_time": 1,
    "status": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListFactorySearchBaselineInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of baseline instances.
  baseline_instances.[N].id
    string    Baseline instance ID.
  baseline_instances.[N].baseline
    object    baseline details.
  baseline_instances.[N].baseline_id
    string    baseline id.
  baseline_instances.[N].baseline_name
    string    baseline task name.
  baseline_instances.[N].baseline_version
    integer    baseline version.
  baseline_instances.[N].priority
    integer    priority.
  baseline_instances.[N].dag
    string    Baseline task instance job dependency graph (including JOB_ID + JOB name + version number + whether it is a critical path node).
  baseline_instances.[N].status
    string    baseline instance status.
  baseline_instances.[N].buffer
    integer    Baseline instance margin, in seconds.
  baseline_instances.[N].estimate_complete_time
    integer    Estimated completion timestamp, in milliseconds.
  baseline_instances.[N].expect_time
    integer    Instance warning timestamp, in milliseconds.
  baseline_instances.[N].finish_status
    string    Is the baseline instance completed.
  baseline_instances.[N].start_time
    integer    Baseline instance start timestamp, in milliseconds.
  baseline_instances.[N].end_time
    integer    Baseline instance end timestamp, in milliseconds. When the finish_status is FINISH, the completion timestamp of the baseline instance is returned.
  baseline_instances.[N].execute_time
    integer    Running timestamp, in milliseconds.
  baseline_instances.[N].error_code
    string    error code.
  baseline_instances.[N].error_message
    string    error message
  baseline_instances.[N].task_instances
    object    task instances.
  baseline_instances.[N].owner_id
    string    owner id.
  baseline_instances.[N].owner_name
    string    owner name.
  baseline_instances.[N].domain_id
    string    domain id.
  baseline_instances.[N].domain_name
    string    domain name.
  baseline_instances.[N].project_id
    string    project id.
  baseline_instances.[N].instance_id
    string    DataArts Studio Instance ID.
  baseline_instances.[N].workspace_id
    string    workspace id.
  baseline_instances.[N].first_alarm_time
    integer    The first alarm timestamp, in milliseconds.
  baseline_instances.[N].last_alarm_time
    integer    Last alarm timestamp, in milliseconds.
  baseline_instances.[N].sla_time
    integer    Instance commitment timestamp, in milliseconds.
  baseline_instances.[N].process_time
    integer    Process timestamps, with units of milliseconds.
  baseline_instances.[N].recover_time
    integer    Restore the timestamp, with the unit being milliseconds.
  baseline_instances.[N].ignore_time
    integer    Ignore the timestamp, with the unit being milliseconds.
  baseline_instances.[N].process_buffer
    integer    Processing duration, set the time required for processing. After setting, event alarms will be paused during this time period, and the processing operation records of the event will be recorded.
  baseline_instances.[N].create_day
    integer    The number of days since creation, indicating the day of the year.
  baseline_instances.[N].instance_type
    string    instance type.
  baseline_instances.[N].process_user_id
    string    process user id.
  baseline_instances.[N].process_user_name
    string    process user name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "baseline_instances": [
    {
      "baseline": null,
      "baseline_id": "5888778043559265437",
      "baseline_name": "44",
      "baseline_version": 1,
      "buffer": 3600000,
      "create_day": 18,
      "dag": null,
      "domain_id": "61c2cde19d9c47cfb2123d4c8ec0d1e8",
      "domain_name": "test_user2",
      "end_time": null,
      "error_code": null,
      "error_message": null,
      "estimate_complete_time": 1737178200533,
      "execute_time": null,
      "expect_time": 1737178200533,
      "finish_status": "UNFINISH",
      "first_alarm_time": 1737181800168,
      "id": "1036839684825106585",
      "ignore_time": null,
      "instance_id": "65212faf-91e2-4914-a116-be71b1aaf49e",
      "instance_type": "HOUR",
      "last_alarm_time": 1737181800168,
      "owner_id": "7b71e498e75d44048c9a22dd3c54f978",
      "owner_name": "test_user1",
      "priority": 3,
      "process_buffer": null,
      "process_time": null,
      "process_user_id": null,
      "process_user_name": null,
      "project_id": "62099355b894428e8916573ae635f1f9",
      "recover_time": null,
      "sla_time": 1737181800533,
      "start_time": null,
      "status": "ERROR",
      "task_instances": null,
      "workspace_id": "62fbba734e634c5087656fc3ff7adf34"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.21203",
  "error_msg": "The value of parameter [workspace_id] does not exist, please check again its value."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
