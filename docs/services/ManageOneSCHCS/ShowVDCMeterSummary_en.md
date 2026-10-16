# ShowVDCMeterSummary

The VDC administrator queries the VDC resource metering information. (If there are more than 1 million data records, you are advised to set region_id.)

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/vdcs/{{vdc_id}}/meters-summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --vdc_id
    required    string    path    VDC ID.
  --end_time
    required    string    query    End time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --locale
    required    string    query    Language displayed on the GUI. The value can be zh_CN (Chinese) or en_US (English).
  --start_time
    required    string    query    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --time_zone
    required    string    query    Time zone information, for example, Asia/Shanghai.
  --az_id
    optional    string    query    AZ ID.
  --limit
    optional    string    query    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --region_id
    optional    string    query    Region ID.
  --resource_type
    optional    string    query    Resource type.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field.
  --start
    optional    string    query    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. Run `hcloud ManageOneSCHCS ShowVDCMeterSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummary --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "az_id": "value",
    "end_time": "value",
    "limit": "value",
    "locale": "value",
    "region_id": "value",
    "resource_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "charge": null,
  "currency": null,
  "meter_summary": [
    {
      "az_id": null,
      "az_name": "all az",
      "charge": null,
      "end_time": null,
      "id": null,
      "region_id": null,
      "region_name": "All region",
      "resource_name": "ARS",
      "resource_num": "0",
      "resource_type": "hws.resource.type.ars",
      "start_time": null,
      "vdc_id": "5679ad18-6492-4663-a0ff-e3e2d3a41028"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
