# ListDiagnosisTasks

This API is used to query the list of diagnosis tasks of a specific DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/diagnosis`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The minimum value is **1**. The maximum value is **1000***. If this parameter is not specified, 10 records are displayed on each page by default.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud DCS ListDiagnosisTasks --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  diagnosis_report_list.[N].report_id
    string    Diagnosis report ID.
  diagnosis_report_list.[N].status
    string    Diagnosis task status.
  diagnosis_report_list.[N].begin_time
    string    Start time of a diagnosis period. Format: 2017-03-31T12:24:46.297Z
  diagnosis_report_list.[N].end_time
    string    End time of a diagnosis period. Format: 2017-03-31T12:24:46.297Z
  diagnosis_report_list.[N].created_at
    string    Time when the diagnosis report is created.
  diagnosis_report_list.[N].node_num
    integer    Number of diagnosed nodes.
  diagnosis_report_list.[N].abnormal_item_sum
    integer    Total number of abnormal diagnosis items.
  diagnosis_report_list.[N].failed_item_sum
    integer    Total number of failed diagnosis items.
  total_num
    integer    Total number of diagnosis reports.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "diagnosis_report_list": [
    {
      "abnormal_item_sum": 2,
      "begin_time": "2021-04-15T06:02:00.000Z",
      "created_at": "2021-04-15T06:12:06.641Z",
      "end_time": "2021-04-15T06:12:00.000Z",
      "failed_item_sum": 0,
      "node_num": 2,
      "report_id": "fb98e37a-3cd9-4c7a-96b1-d878266019e2",
      "status": "finished"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
