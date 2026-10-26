# ListHealthReportTask

Querying Instance Diagnosis Reports

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/get-instance-health-report-task-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    End time in Unix timestamp format, in milliseconds
  --start_at
    required    integer    query    Start time in Unix timestamp format, in milliseconds
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is 10, and the maximum value is 200.
  --offset
    optional    integer    query    Offset. If offset is set to N, the resource query starts from the N+1 piece of data. The value is 0 by default, indicating that the query starts from the first piece of data. The value must be a number but cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListHealthReportTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListHealthReportTask --skeleton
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
    "end_at": 1,
    "limit": 1,
    "offset": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListHealthReportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of diagnosis reports
  health_report_task_list.[N].task_id
    string    Report ID
  health_report_task_list.[N].instance_id
    string    Instance ID
  health_report_task_list.[N].create_at
    integer    Creation time in Unix timestamp format, in milliseconds
  health_report_task_list.[N].report_status
    string    Diagnosis status
  health_report_task_list.[N].risk_count
    integer    Number of risks
  health_report_task_list.[N].origin
    string    Trigger source
  health_report_task_list.[N].start_at
    integer    Diagnosis start time (in Unix timestamp format) in a daily report, in milliseconds
  health_report_task_list.[N].end_at
    integer    Diagnosis end time (in Unix timestamp format) in a daily report, in milliseconds
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "health_report_task_list": [
    {
      "create_at": 1727200803179,
      "end_at": 1727150400211,
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "origin": "SYSTEM",
      "report_status": "SUCCESS",
      "risk_count": 1,
      "start_at": 1727064000211,
      "task_id": "8aa02bb1-ca4a-4724-ad3b-00993d6e08e0"
    }
  ],
  "total": 22
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
