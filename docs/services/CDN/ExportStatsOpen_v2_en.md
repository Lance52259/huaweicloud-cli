# ExportStatsOpen

This API is used to export CDN data.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/statistics/stats/export`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID.
    > You can obtain the enterprise project ID by calling the **ListEnterpriseProject** API of EPS.
    
    **Constraints**
    - This parameter is valid only when the enterprise project function is enabled. It specifies the enterprise project to which the resource belongs.
    - This parameter is mandatory when you use an IAM user to call this API.
    **Range**
    **all**: all projects
    **Default Value**
    N/A
  --action
    optional    string    body    **Definition**
    Type of the data to be exported.
    **Constraints**
    N/A
    **Range**
    - **export_country_summary**: country and region statistics
    - **export_mgtv_detail**: Mango TV domain name statistics
    - **export_month_user_charge**: CDR and billing data for monthly billing users
    - **export_m5**: 5-minute granularity statistics
    **Default Value**
    N/A
  --country
    optional    string    body    **Definition**
    Country and region codes.
    **Constraints**
    - Do not pass this parameter when carrier statistics are queried.
    - Do not pass this parameter when top URL (top_url) statistics are queried.
    - Set this parameter to **cn** (China) when regional statistics are queried.
    
    **Range**
    - Separate multiple values with commas (,).
    - Use **all** to represent all options. For details, see the appendix.
    **Default Value**
    N/A
  --domain_name
    optional    string    body    **Definition**
    Domain name list.
    > Multiple domain names are allowed.
    
    **Constraints**
    N/A
    **Range**
    - Separate multiple domain names with commas (,).
    - Set this parameter to **all** to cover the reports for all domain names under the account.
    **Default Value**
    N/A
  --end_time
    optional    integer    body    **Definition**
    Export end time.
    **Constraints**
    N/A
    **Range**
    The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
    **Default Value**
    N/A
  --group_by
    optional    string    body    **Definition**
    Data grouping method.
    **Constraints**
    N/A
    **Range**
    - This parameter is valid only when **action** is set to **export_country_summary**.
    - **country**: by country and region
    **Default Value**
    N/A
  --service_area
    optional    string    body    **Definition**
    Service area.
    **Constraints**
    If the service area is the Chinese mainland or global, the acceleration domain name must be licensed by the MIIT.
    **Range**
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    - **global**: global
    **Default Value**
    **mainland_china**: Chinese mainland
  --start_time
    optional    integer    body    **Definition**
    Export start time.
    **Constraints**
    N/A
    **Range**
    The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
    **Default Value**
    N/A
  --stat_type
    optional    string    body    **Definition**
    - Metric type.
    **Constraints**
    N/A
    **Range**
    - **flux**: traffic
    - **req_num**: number of requests
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CDN ExportStatsOpen/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ExportStatsOpen/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "country": "value",
    "domain_name": "value",
    "end_time": 1,
    "group_by": "value",
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CDN ExportStatsOpen/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
