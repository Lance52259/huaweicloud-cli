# ListInstanceHealthReportTasks

List instance health report task

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/health-report/{{instance_id}}/get-instance-health-report-task-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_at
    optional    string    query    End time (Unix timestamp, in milliseconds)
  --page_num
    optional    string    query    Page number
  --page_size
    optional    string    query    Number of records per page
  --start_at
    optional    string    query    Start time (Unix timestamp, in milliseconds)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListInstanceHealthReportTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInstanceHealthReportTasks --skeleton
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
    "end_at": "value",
    "page_num": "value",
    "page_size": "value",
    "start_at": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListInstanceHealthReportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Diagnostic report total count
  health_report_task_list.[N].task_id
    string    Report ID
  health_report_task_list.[N].instance_id
    string    Instance ID
  health_report_task_list.[N].create_at
    integer    Creation time (Unix timestamp), in milliseconds
  health_report_task_list.[N].report_status
    string    Diagnostic status
  health_report_task_list.[N].risk_count
    integer    Number of risk points
  health_report_task_list.[N].origin
    string    Trigger source
  health_report_task_list.[N].start_at
    integer    Start time of daily report diagnostic interval (Unix timestamp), in milliseconds
  health_report_task_list.[N].end_at
    integer    End time of daily report diagnostic interval (Unix timestamp), in milliseconds
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
