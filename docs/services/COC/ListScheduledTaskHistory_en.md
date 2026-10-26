# ListScheduledTaskHistory

get scheduled task history list

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/schedule/task/history`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    Number per page
  --task_id
    required    string    query    ID of ScheduledTask
  --finished_end_time
    optional    integer    query    Query end interval timestamp of the end time parameter
  --finished_start_time
    optional    integer    query    Query start interval timestamp of the end time parameter
  --id
    optional    string    query    Work Order ID
  --marker
    optional    string    query    ID of the last record on the previous page.
  --offset
    optional    integer    query    Pagination Pointer
  --region
    optional    string    query    Region
  --sort_dir
    optional    string    query    Sort by, asc、desc
  --sort_key
    optional    string    query    Sorting field name, Support started_time,finished_time
  --started_end_time
    optional    integer    query    Query end interval timestamp of the start time parameter
  --started_start_time
    optional    integer    query    Query start interval timestamp of the start time parameter
  --status
    optional    string    query    Status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListScheduledTaskHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListScheduledTaskHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "finished_end_time": 1,
    "finished_start_time": 1,
    "id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "region": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "started_end_time": 1,
    "started_start_time": 1,
    "status": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListScheduledTaskHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total of scheduledTask history list
  next_maker
    string    Page Break Marker
  scheduled_task_history_list.[N].id
    string    History record ID
  scheduled_task_history_list.[N].task_type
    string    Reference Task Type
  scheduled_task_history_list.[N].execution_id
    string    Execution ID
  scheduled_task_history_list.[N].associated_task_name
    string    Associated Task Name
  scheduled_task_history_list.[N].associated_task_name_en
    string    Associated Task Name(En)
  scheduled_task_history_list.[N].region
    string    Region
  scheduled_task_history_list.[N].created_by
    string    Creator
  scheduled_task_history_list.[N].started_time
    integer    Start Timestamp
  scheduled_task_history_list.[N].finished_time
    integer    End Timestamp
  scheduled_task_history_list.[N].status
    string    Status
  scheduled_task_history_list.[N].execution_msg
    string    Execution result description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "next_maker": "string",
  "scheduled_task_history_list": [
    {
      "associated_task_name": "string",
      "associated_task_name_en": "string",
      "created_by": "string",
      "execution_id": "string",
      "execution_msg": "string",
      "finished_time": 0,
      "id": "string",
      "region": "string",
      "started_time": 0,
      "status": "string",
      "task_type": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
