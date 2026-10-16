# ListSecurityReport

This API is used to query the list on the report overview page.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/report/report-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --report_category
    optional    string    query    **Definition**
    "Report type. If this parameter is not specified, all reports are selected by default."
    **Constraints**
    N/A
    **Range**
    - **daily_report**: daily security reports
    - **weekly_report**: weekly security reports
    - **monthly_report**: monthly security reports
    - **custom_report**: custom security reports
    **Default Value**
    N/A. If this parameter is not specified, all options are selected by default.
```

## Examples

1. Run `hcloud HSS ListSecurityReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListSecurityReport --skeleton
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
    "report_category": "value"
  }
}
```

```bash
hcloud HSS ListSecurityReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].report_id
    integer    **Definition**
    Report ID.
    **Range**
    10 to 2,147,483,647 characters
  data_list.[N].report_sub_id
    integer    **Definition**
    Report sub ID.
    **Range**
    10 to 2,147,483,647 characters
  data_list.[N].default_report
    boolean    **Definition**
    Whether the default value is used. The default value cannot be deleted.
    **Range**
    - **true**: yes
    - **false**: no
  data_list.[N].latest_create_time
    integer    **Definition**
    Latest generation time, in milliseconds. (If the returned value is null, the generation has not been performed.)
    **Range**
    N/A
  data_list.[N].report_name
    string    **Definition**
    Report name
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].report_category
    string    **Definition**
    Report type.
    **Range**
    - **daily_report**: daily security reports
    - **weekly_report**: weekly security reports
    - **monthly_report**: monthly security reports
    - **custom_report**: custom security reports
  data_list.[N].report_status
    string    **Definition**
    Report enabling status.
    **Range**
    - **opened**
    - **closed**
  data_list.[N].report_create_time
    integer    **Definition**
    Report creation time.
    **Range**
    N/A
  data_list.[N].sending_period
    string    **Definition**
    Time range for sending reports.
    **Range**
      - **morning**: 00:00 to 06:00
      - **noon**: 06:00 to 12:00
      - **afternoon**: 12:00 to 18:00
      - **evening**: 18:00 to 24:00
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "default_report": true,
      "latest_create_time": 1782866705120,
      "report_category": "monthly_report",
      "report_create_time": 1685332800544,
      "report_id": 62,
      "report_name": "default monthly security report",
      "report_status": "opened",
      "report_sub_id": 1873630,
      "sending_period": "noon"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
