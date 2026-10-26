# ListScheduledTasks

This API is used to query scheduled tasks based on specified conditions.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/scheduled-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    Task creation end time in the "yyyy-mm-ddThh:mm:ssZ" format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, if the time zone offset is one hour, the value of Z is +0100. If this parameter is not transferred, the current time is used by default.
  --instance_id
    optional    string    query    Instance ID. If this parameter is not specified, all instances that meet the search criteria are queried by default.
  --job_name
    optional    string    query    Task name. This parameter is left blank by default. The value can be:
    RESIZE_FLAVOR: Change vCPUs and memory of an instance.
  --job_status
    optional    string    query    Task execution status. This parameter is left blank by default. Value:
    - Pending: The task is not executed.
    - Running: The task is being executed.
    - Completed: The task is successfully executed.
    - Failed: The task fails to be executed.
    - Canceled: The task is canceled.
  --limit
    optional    integer    query    The number of resources to be queried. If this parameter is not transferred, the default value 10 is used. The value ranges from 1 to 100.
  --offset
    optional    integer    query    The index offset. The query starts from the next piece of data indexed by this parameter. The value is 0 by default.
  --start_time
    optional    string    query    Task creation start time in the "yyyy-mm-ddThh:mm:ssZ" format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, if the time zone offset is one hour, the value of Z is +0100. If this parameter is not transferred, the time zone offset is seven days before the current time by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListScheduledTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListScheduledTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "instance_id": "value",
    "job_name": "value",
    "job_status": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListScheduledTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of records.
  schedules.[N].job_id
    string    Task ID.
  schedules.[N].job_name
    string    Task name. The value can be:
    RESIZE_FLAVOR: Change vCPUs and memory of an instance.
  schedules.[N].job_status
    string    Task execution status. Values:
      Running: The task is being executed.
      Completed: The task is successfully executed.
      Failed: The task fails to be executed.
      Pending: The task is not executed.
  schedules.[N].instance_id
    string    DB instance ID.
  schedules.[N].instance_name
    string    DB instance name.
  schedules.[N].instance_status
    string    DB instance status. Values:
      createfail: The instance failed to be created.
      creating: The instance is being created.
      normal: The instance is running properly.
      abnormal: The instance is abnormal.
      deleted: The instance has been deleted.
  schedules.[N].create_time
    string    Task creation time in the "yyyy-mm-ddThh:mm:ssZ" format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, if the time zone offset is one hour, the value of Z is +0100.
  schedules.[N].start_time
    string    Task start time in the "yyyy-mm-ddThh:mm:ssZ" format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, if the time zone offset is one hour, the value of Z is +0100.
  schedules.[N].end_time
    string    Task end time in the "yyyy-mm-ddThh:mm:ssZ" format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, if the time zone offset is one hour, the value of Z is +0100.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "schedules": [
    {
      "create_time": "2019-05-26T10:41:14+0000",
      "end_time": "2019-05-26T12:51:14+0000",
      "instance_id": "a2b33e2077ee41e397e57cd2f022b72fin02",
      "instance_name": "dds-zzx-recover",
      "instance_status": "normal",
      "job_id": "3861199d-c196-4791-bcd0-b45fde754f50",
      "job_name": "RESIZE_FLAVOR",
      "job_status": "Pending",
      "start_time": "2019-05-26T10:41:14+0000"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
