# ListSecurityReportHistoryPeriods

This API is used to query the list of historical security report statistics periods.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/security-report/history-periods`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_id
    required    string    query    **Definition**
    ID of the subscription for the query. You can obtain the ID by calling the API for querying security report subscriptions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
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
    Start position of the pagination query. This parameter specifies from which record you want to retrieve (counting starts from 0).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
```

## Examples

```bash
hcloud WAF ListSecurityReportHistoryPeriods --cli-profile=profileName --project_id=value --subscription_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Total number of records in the historical statistical period of the security report.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    0
  items.[N].report_id
    string    **Definition**
    Report ID, which uniquely identifies the security report corresponding to the historical statistical period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].subscription_id
    string    **Definition**
    Subscription ID, which is associated with the security report subscription of the historical statistical period.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "report_id": "b4e80ab721ca43e5bc515746d80c6190",
      "stat_period": {
        "begin_time": 1757433600000,
        "end_time": 1757606399999
      },
      "subscription_id": "88c8dfefe647462ea82f8aa7b03c4183"
    }
  ],
  "total": 1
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
