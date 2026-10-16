# ShowMetersMonthlyAccount

Query monthly bills of a tenant.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/metrics/monthly-account`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --end_time
    required    string    query    End time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --local
    required    string    query    Language displayed on the GUI. The value can be zh_CN (Chinese) or en_US (English).
  --start_time
    required    string    query    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --tenant_id
    required    string    query    VDC ID.
  --tenant_type
    required    string    query    Tenant type. The value can be a first-level VDC ID, deleted first-level VDC ID, tenant ID, deleted tenant ID, VDC ID, or deleted VDC ID.
  --time_zone
    required    string    query    Time zone information.
  --az_id
    optional    string    query    AZ ID.
  --region_id
    optional    string    query    Region ID.
  --region_type
    optional    string    query    Region type.
```

## Examples

1. Run `hcloud ManageOneSCHCS ShowMetersMonthlyAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowMetersMonthlyAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "az_id": "value",
    "end_time": "value",
    "local": "value",
    "region_id": "value",
    "region_type": "value",
    "start_time": "value",
    "tenant_id": "value",
    "tenant_type": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowMetersMonthlyAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": "RMB",
  "monthlyAccount": [
    {
      "charge": "1.000000",
      "end_time": "2018-07-31 23:59:59",
      "start_time": "2018-07-01 00:00:00",
      "year_month": "2018-07"
    },
    {
      "charge": "1.000000",
      "end_time": "2018-06-30 23:59:59",
      "start_time": "2018-06-01 00:00:00",
      "year_month": "2017-06"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
