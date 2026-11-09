# ListMonitorLog

This API is used to query all logs of a task.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks/{{task_id}}/monitor-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --task_id
    required    string    path    Task ID, the unique identifier of a task.
  --begin_time
    optional    integer    query    Start time for the logs to be queried. The value is in the format of timestamp(ms) and uses the UTC time zone.
  --end_time
    optional    integer    query    End time for the logs to be queried. The value is in the format of timestamp(ms) and uses the UTC time zone.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --offset
    optional    integer    query    Offset of pagination in pagination query. The query starts from this offset. If the offset is less than 0, the value is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListMonitorLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListMonitorLog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListMonitorLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  entities.[N].data_count
    integer    Number of successful data records.
  entities.[N].data_size
    number    Size of success data. The value is a floating-point number.
  entities.[N].data_size_unit
    string    Unit for measuring the size of success data.
  entities.[N].detail_logs.[N].data_count
    integer    Number of successful data records.
  entities.[N].detail_logs.[N].data_size
    number    Size of success data. The value is a floating-point number.
  entities.[N].detail_logs.[N].data_size_unit
    string    Unit for measuring the size of success data.
  entities.[N].detail_logs.[N].dirty_data_count
    integer    Number of abnormal data records.
  entities.[N].detail_logs.[N].id
    string    Unique ID generated each time when a task is executed.
  entities.[N].detail_logs.[N].position
    string    Phase at which the current step is.
     - ADAPTER (initialization phase)
     - READER (reader phase)
     - WRITER (writer phase)
  entities.[N].detail_logs.[N].position_status
    string    Status of the current step of a task.
     - NORMAL (currently running)
     - NODE_END (current node ends normally)
     - RUNTIME_CANCEL (task canceled)
     - TASK_END (current task ends normally)
     - RUNTIME_ERR (runtime error)
     - INTERNAL_ERR (internal program error)
  entities.[N].detail_logs.[N].remarks
    string    Execution details.
  entities.[N].detail_logs.[N].spend_time
    integer    Execution duration, in milliseconds.
  entities.[N].detail_logs.[N].stage
    string    FDI plug-in to which the current step belongs, for example, adapter, apireader, and rdbwriter.
  entities.[N].detail_logs.[N].status
    integer    Detailed task execution status. The status codes are classified as follows: 100 to 499 for the reader side, 500 to 899 for the writer side, and 900 and beyond for others.
     - 16 (task forcibly canceled)
     - 99 (task starts)
     - 100 (reader task starts)
     - 101 (reader task ends)
     - 102 (reading data)
     - 103 (reading data source exception)
     - 104 (reading data ends)
     - 105 (0 reading data)
     - 106 (reading task forcibly canceled)
     - 107 (task interrupted in the reader plugin)
     - 108 (reader task resumes)
     - 500 (writer task starts)
     - 501 (writer task ends)
     - 502 (data being written)
     - 503 (destination exception)
     - 504 (data writing ends)
     - 505 (writer task forcibly canceled)
     - 506 (task interrupted in the writer plugin)
     - 507 (writer task resumed)
     - 900 (scheduling request received)
     - 901 (task execution ends)
     - 902 (task execution ends and data integrity check is being performed)
     - 903 (output data integrity check results)
     - 904 (Data loss detected after data integrity check. Data compensation is being performed.)
     - 905 (output data compensation results)
     - 906 (reader tasks being queued (platform resources))
     - 907 (reader tasks rejected because last scheduling not completed yet)
     - 908 (writer tasks being queued (platform resources))
     - 909 (writer task rejected because last scheduling not completed yet)
     - 911 (Reader task not started normally. Check whether the network is normal and whether the parameters are correct.)
     - 912 (Writer task not started normally. Check whether the network is normal and whether the parameters are correct.)
     - 913 (task scheduling request failure)
     - 914 (task rejected because last scheduling not completed yet)
     - 915 (task not running properly)
     - 916 (task log report abnormal)
  entities.[N].detail_logs.[N].step_begin_time
    integer    Start time of this step. The value is in the format of timestamp(ms) and uses the UTC time zone.
  entities.[N].detail_logs.[N].step_end_time
    integer    End time of this step. The value is in the format of timestamp(ms) and uses the UTC time zone.
  entities.[N].dirty_data_count
    integer    Number of abnormal data records.
  entities.[N].dispatch_time
    integer    Scheduled execution time. The value is in the format of timestamp(ms) and uses the UTC time zone.
  entities.[N].end_time
    integer    End time of the current execution. The value is in the format of timestamp(ms) and uses the UTC time zone.
  entities.[N].execute_status
    string    Task execution status.
     - UNSTARTED
     - WAITING
     - RUNNING
     - SUCCESS
     - CANCELLED
     - ERROR
  entities.[N].id
    string    Trace ID of a single task.
  entities.[N].position
    string    Phase to which the task is executed.
     - ADAPTER (initialization phase)
     - READER (reader phase)
     - WRITER (writer phase)
  entities.[N].position_status
    string    Status of the current task execution phase.
     - NORMAL (currently running)
     - NODE_END (current node ends normally)
     - RUNTIME_CANCEL (task canceled)
     - TASK_END (current task ends normally)
     - RUNTIME_ERR (runtime error)
     - INTERNAL_ERR (internal program error)
  entities.[N].read_spend_time
    integer    Read execution duration, in milliseconds. This parameter is available only for scheduled tasks.
  entities.[N].remarks
    string    Brief information about the execution result.
  entities.[N].spend_time
    integer    Execution duration, in milliseconds.
  entities.[N].start_time
    integer    Start time of the current execution. The value is in the format of timestamp(ms) and uses the UTC time zone.
  entities.[N].status
    integer    Detailed task execution status. The status codes are classified as follows: 100 to 499 for the reader side, 500 to 899 for the writer side, and 900 and beyond for others.
     - 16 (task forcibly canceled)
     - 99 (task starts)
     - 100 (reader task starts)
     - 101 (reader task ends)
     - 102 (reading data)
     - 103 (reading data source exception)
     - 104 (reading data ends)
     - 105 (0 reading data)
     - 106 (reading task forcibly canceled)
     - 107 (task interrupted in the reader plugin)
     - 108 (reader task resumes)
     - 500 (writer task starts)
     - 501 (writer task ends)
     - 502 (data being written)
     - 503 (destination exception)
     - 504 (data writing ends)
     - 505 (writer task forcibly canceled)
     - 506 (task interrupted in the writer plugin)
     - 507 (writer task resumed)
     - 900 (scheduling request received)
     - 901 (task execution ends)
     - 902 (task execution ends and data integrity check is being performed)
     - 903 (output data integrity check results)
     - 904 (Data loss detected after data integrity check. Data compensation is being performed.)
     - 905 (output data compensation results)
     - 906 (reader tasks being queued (platform resources))
     - 907 (reader tasks rejected because last scheduling not completed yet)
     - 908 (writer tasks being queued (platform resources))
     - 909 (writer task rejected because last scheduling not completed yet)
     - 911 (Reader task not started normally. Check whether the network is normal and whether the parameters are correct.)
     - 912 (Writer task not started normally. Check whether the network is normal and whether the parameters are correct.)
     - 913 (task scheduling request failure)
     - 914 (task rejected because last scheduling not completed yet)
     - 915 (task not running properly)
     - 916 (task log report abnormal)
  entities.[N].write_spend_time
    integer    Write execution duration, in milliseconds.
  size
    integer    Number of logs on the current page.
  total
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
