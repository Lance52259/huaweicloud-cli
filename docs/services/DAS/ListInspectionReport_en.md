# ListInspectionReport

Querying Inspection Report List

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/batch-inspection/health-report-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastore_type
    required    string    query    Datastore type. MySQL, TaurusDB, GaussDB, and MariaDB are supported.
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
  --asc
    optional    boolean    query    Sorting order (true:ascending order; false:descending order)
  --health_rank
    optional    string    query    Health Rank
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --sort_field
    optional    string    query    Sort Field
```

## Examples

1. Run `hcloud DAS ListInspectionReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInspectionReport --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "datastore_type": "value",
    "end_at": 1,
    "health_rank": "value",
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListInspectionReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total
  batch_inspection_report_list.[N].task_id
    string    Task ID
  batch_inspection_report_list.[N].instance_id
    string    Instance ID
  batch_inspection_report_list.[N].instance_name
    string    Instance Name
  batch_inspection_report_list.[N].cpu
    integer    Number of CPU cores of an instance.
  batch_inspection_report_list.[N].mem
    integer    Instance memory size. The unit is GB.
  batch_inspection_report_list.[N].disk_size
    integer    Disk size. The unit is GB.
  batch_inspection_report_list.[N].create_at
    integer    Diagnosis Report Creation Time (Unix timestamp), in milliseconds.
  batch_inspection_report_list.[N].start_at
    integer    Diagnosis Report Start Time (Unix timestamp), in milliseconds.
  batch_inspection_report_list.[N].end_at
    integer    Diagnosis Report End Time (Unix timestamp), in milliseconds.
  batch_inspection_report_list.[N].health_rank
    string    Health Rank
  batch_inspection_report_list.[N].score
    number    Score
  batch_inspection_report_list.[N].lost_points_detail_list.[N].risk_level
    string    Risk Level
  batch_inspection_report_list.[N].lost_points_detail_list.[N].metric
    string    Score deduction item
  batch_inspection_report_list.[N].lost_points_detail_list.[N].metric_value
    number    Metric Value
  batch_inspection_report_list.[N].lost_points_detail_list.[N].deducted_points
    number    Deducted score
  batch_inspection_report_list.[N].lost_points_detail_list.[N].deducted_condition
    string    Deducted condition
  batch_inspection_report_list.[N].lost_points_detail_list.[N].deducted_formula
    string    Deducted formula
  batch_inspection_report_list.[N].lost_points_detail_list.[N].suggestions
    string    Suggestions
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "batch_inspection_report_list": [
    {
      "cpu": 0,
      "create_at": 0,
      "disk_size": 0,
      "end_at": 0,
      "health_rank": "string",
      "instance_id": "string",
      "instance_name": "string",
      "lost_points_detail_list": [
        {
          "deducted_condition": "string",
          "deducted_formula": "string",
          "deducted_points": 0,
          "metric": "string",
          "metric_value": 0,
          "risk_level": "string",
          "suggestions": "string"
        }
      ],
      "mem": 0,
      "score": 0,
      "start_at": 0,
      "task_id": "string"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
