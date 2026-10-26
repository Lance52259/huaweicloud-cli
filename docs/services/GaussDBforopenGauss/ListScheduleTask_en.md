# ListScheduleTask

This API is used to query the scheduled tasks in the task center.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/schedule-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --end_time
    optional    string    query    **Definition**:
    End time.  The value is in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    optional    string    query    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1–100
    **Default Value**:
    100
  --name
    optional    string    query    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    0–2,147,483,647
    **Default Value**:
    0: The query starts from the first data record.
  --start_time
    optional    string    query    **Definition**:
    Start time.  The value is in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --status
    optional    string    query    **Definition**:
    Task status.
    **Constraints**:
    N/A
    **Range**:
    Running  Completed  Failed  Pending  Canceled
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListScheduleTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListScheduleTask --skeleton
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
    "limit": 1,
    "name": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListScheduleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].task_id
    string    **Definition**:
    Task ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].task_name
    string    **Definition**:
    Task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].status
    string    **Definition**:
    Instance status.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    BUILD: The instance is being created.
    **Default Value**:
    N/A
  tasks.[N].create_time
    string    **Definition**:
    Time when the hot patch was created. The value is a UNIX timestamp in milliseconds.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].start_time
    string    **Definition**:
    Backup time window. Automated backups will be created during the backup time window.
    **Constraints**:
    N/A
    **Range**:
    The value cannot be left blank. It must be a valid value in the hh:mm-HH:MM format. The current time is the UTC time.    The HH value must be 1 greater than the hh value.  The values of mm and MM must be the same and must be set to 00.   Example value:    08:00-09:00  23:00-00:00   If backup_strategy in the request body is left blank, 02:00-03:00 is returned for start_time by default.
    **Default Value**:
    N/A
  tasks.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].instance_name
    string    **Definition**:
    Instance name in the current region.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].task_content
    string    **Definition**:
    Task information.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "create_time": "2024-11-16T01:47:20+0800",
      "instance_id": "881208cd129e40e0ae587841e7c6ace1in14",
      "instance_name": "gauss-3c7d",
      "start_time": "2024-11-17T01:47:20+0800",
      "status": "Completed",
      "target_config": "8.102.0.2",
      "task_id": "c5e5a9a52a294302a3667953d4fd1357",
      "task_name": "Example"
    },
    {
      "create_time": "2024-11-16T01:47:20+0800",
      "instance_id": "27d88813dc544177b6777671edeb3a72in14",
      "instance_name": "gauss-7c77",
      "start_time": "2024-11-17T01:47:20+0800",
      "status": "Canceled",
      "target_config": "8.102.0.1",
      "task_id": "574b4727fd344fb7be666cccd02560ae",
      "task_name": "Example"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
