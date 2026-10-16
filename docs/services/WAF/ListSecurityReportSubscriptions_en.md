# ListSecurityReportSubscriptions

This API is used to query the security report subscription list.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/security-report/subscriptions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    required    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **all_granted_eps**: all enterprise projects.
    
    **Default Value**
    all_granted_eps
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
  --report_category
    optional    string    query    **Definition**
    Report type.
    **Constraints**
    N/A
    **Range**
    - **daily_report**: daily security reports
    - **weekly_report**: weekly security reports
    - **monthly_report**: monthly security reports
    - **custom_report**: custom security reports
    
    **Default Value**
    N/A
  --report_name
    optional    string    query    **Definition**
    Report template name.
    **Constraints**
    N/A
    **Range**
    Enter a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), periods (.), and colons (:) are allowed.
    **Default Value**
    N/A
  --report_status
    optional    string    query    **Definition**
    Status.
    **Constraints**
    N/A
    **Range**
    - **opened**: enabled
    - **closed**: disabled
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud WAF ListSecurityReportSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListSecurityReportSubscriptions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "report_category": "value",
    "report_name": "value",
    "report_status": "value"
  }
}
```

```bash
hcloud WAF ListSecurityReportSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of security report subscriptions.
  items.[N].subscription_id
    string    **Definition**
    subscription ID.
    **Range**
    N/A
  items.[N].report_id
    string    **Definition**
    Report ID.
    **Range**
    N/A
  items.[N].report_name
    string    **Definition**
    Report template name.
    **Range**
    Enter a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), periods (.), and colons (:) are allowed.
  items.[N].sending_period
    string    **Definition**
    Time range for sending reports.
    **Range**
    - **morning**: 00:00-06:00
    - **noon**: 06:00-12:00
    - **afternoon**: 12:00-18:00
    - **evening**: 18:00-24:00
  items.[N].report_category
    string    **Definition**
    Report type.
    **Range**
    - **daily_report**: daily security reports.
    - **weekly_report**: weekly security reports
    - **monthly_report**: monthly security reports
    - **custom_report**: custom security reports
  items.[N].report_status
    string    **Definition**
    Status.
    **Range**
    - **opened**: enabled
    - **closed**: disabled
  items.[N].is_all_enterprise_project
    boolean    **Definition**
    Whether all enterprise projects are included.
    **Range**
    - **true**: all enterprise projects
    - **false**: not all enterprise projects
  items.[N].enterprise_project_id
    string    **Definition**
    ID of the enterprise project included in the current report.
    **Range**
    N/A
  items.[N].template_eps_id
    string    **Definition**
    Enterprise project the generated report belongs to.
    **Range**
    N/A
  items.[N].is_report_created
    boolean    **Definition**
    Report status.
    **Range**
    - **true**: generated
    - **false**: not generated
  items.[N].latest_create_time
    integer    **Definition**
    Time the report was generated.
    **Range**
    13-bit millisecond timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "enterprise_project_id": "all_granted_eps",
      "is_all_enterprise_project": true,
      "is_report_created": true,
      "latest_create_time": 1741197940369,
      "report_category": "monthly_report",
      "report_id": "76200fad90d84e19be8015f9e956fbe3",
      "report_name": "test",
      "report_status": "opened",
      "sending_period": "morning",
      "subscription_id": "25e9444bb9634aaca0d0258964d254b3",
      "template_eps_id": "0"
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
