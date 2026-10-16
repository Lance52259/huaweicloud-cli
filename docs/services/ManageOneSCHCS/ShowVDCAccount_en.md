# ShowVDCAccount

Query tenant bills.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/metrics/vdc/account`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --current_vdc_id
    required    string    query    Current VDC ID.
  --end_time
    required    string    query    End time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --local
    required    string    query    Language displayed on the GUI. The value can be zh_CN (Chinese) or en_US (English).
  --query_type_id
    required    string    query    VDC ID.
  --start_time
    required    string    query    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --time_zone
    required    string    query    Time zone information, for example, Asia/Shanghai.
  --az_id
    optional    string    query    AZ ID.
  --region_id
    optional    string    query    Region ID.
  --region_type
    optional    string    query    Region type.
  --vdc_name
    optional    string    query    VDC name.
```

## Examples

1. Run `hcloud ManageOneSCHCS ShowVDCAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowVDCAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "az_id": "value",
    "current_vdc_id": "value",
    "end_time": "value",
    "local": "value",
    "query_type_id": "value",
    "region_id": "value",
    "region_type": "value",
    "start_time": "value",
    "time_zone": "value",
    "vdc_name": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowVDCAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "VDCAccount": [
    {
      "charge": "1.000000",
      "upper_vdc_id": "XXX",
      "vdc_id": "XXX",
      "vdc_level": 1,
      "vdc_name": "XXX"
    },
    {
      "charge": "1.000000",
      "upper_vdc_id": "XXX",
      "vdc_id": "XXX",
      "vdc_level": 2,
      "vdc_name": "XXX"
    }
  ],
  "currency": "RMB"
}
```

## Common Error Codes

No built-in error code data for this service.
