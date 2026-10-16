# ShowVDCMeterSummaryMeterKeyDetail

The VDC administrator queries the metering metric details of the specified resource type in a VDC. (If there are more than 1 million data records, you are advised to set region_id.)

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/vdcs/{{vdc_id}}/meters-summary/detail/meterkey`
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
  --meter_id
    required    string    query    ID of a metering metric, which can be obtained from the page
  --resource_id
    required    string    query    Resource ID, which uniquely identifies a resource instance. The value is in the format of Resource ID::Resource name.
  --start_time
    required    string    query    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --time_zone
    required    string    query    Time zone information.
  --limit
    optional    string    query    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field.
  --start
    optional    string    query    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. Run `hcloud ManageOneSCHCS ShowVDCMeterSummaryMeterKeyDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummaryMeterKeyDetail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": "value",
    "locale": "value",
    "meter_id": "value",
    "resource_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummaryMeterKeyDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meterDetails": [
    {
      "durTime": "310725",
      "endTime": "2018-01-07 18:00:00",
      "id": null,
      "meterUsage": "1",
      "meterValue": "86.31",
      "resourceId": "a33ffa33-60b7-494a-802c-285ee48009e7",
      "resourceName": "ljt_user",
      "startTime": "2018-01-04 03:41:15"
    }
  ],
  "meterName": "ECS-CPU",
  "meterUnit": "Number-Hour",
  "total": 21
}
```

## Common Error Codes

No built-in error code data for this service.
