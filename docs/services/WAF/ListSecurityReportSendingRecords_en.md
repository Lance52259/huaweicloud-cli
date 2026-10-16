# ListSecurityReportSendingRecords

This API is used to query the sending records of a security report.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/security-report/sending-records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of records returned on each page of a paginated query. This parameter specifies how many records you want to retrieve each time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset. The records after this offset will be queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --report_category
    optional    string    query    **Definition**
    Type of the report to be queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --report_name
    optional    string    query    **Definition**
    Name of the report to be queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud WAF ListSecurityReportSendingRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListSecurityReportSendingRecords --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "report_category": "value",
    "report_name": "value"
  }
}
```

```bash
hcloud WAF ListSecurityReportSendingRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Total number of security report sending records.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    0
  items.[N].report_id
    string    **Definition**
    Report ID, which uniquely identifies the security report corresponding to the sending record.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].subscription_id
    string    **Definition**
    Subscription ID, which is associated with the security report subscription of the sending record.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].report_name
    string    **Definition**
    Report name, which is the name of the security report corresponding to the sending record.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].stat_period.begin_time
    integer    **Definition**
    Start time, which is the start timestamp (in milliseconds) of the statistical period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].stat_period.end_time
    integer    **Definition**
    End time, which is the end timestamp (in milliseconds) of the statistical period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].report_category
    string    **Definition**
    Report type you want to subscribe to; for example, **daily_report** indicates the daily security report.
    **Constraints**
    N/A
    **Range**
    - **daily_report**: daily report
    - **weekly_report**: weekly report
    - **monthly_report**: monthly report
    - **custom_report**: custom report
    
    **Default Value**
    N/A
  items.[N].sending_time
    integer    **Definition**
    Sending time, which is the timestamp (in milliseconds) when the report was sent.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "report_category": "daily_report",
      "report_id": "ef1197d6b9a940768c19b13ff2373f5d",
      "report_name": "testday",
      "sending_time": 1757030706473,
      "stat_period": {
        "begin_time": 1756915200000,
        "end_time": 1757001599999
      },
      "subscription_id": "f299223919aa42a18758126166144825"
    },
    {
      "report_category": "daily_report",
      "report_id": "78717f2e979849cfaa30523f431f1899",
      "report_name": "testday",
      "sending_time": 1751846725603,
      "stat_period": {
        "begin_time": 1751731200000,
        "end_time": 1751817599999
      },
      "subscription_id": "f299223919aa42a18758126166144825"
    }
  ],
  "total": 527
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
