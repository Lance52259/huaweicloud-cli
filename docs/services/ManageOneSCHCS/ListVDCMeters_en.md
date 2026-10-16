# ListVDCMeters

The VDC administrator queries the metering statistics of the specified VDC. (If there are more than 1 million data records, you are advised to set region_id.)

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/vdcs/{{vdc_id}}/meters`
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
  --spec_type
    required    string    query    Type of the queried metering metric. The value can be atom (atomic metering), flavor (specification metering), or all (all metering).
  --start_time
    required    string    query    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --time_zone
    required    string    query    Time zone information.
  --az_id
    optional    string    query    AZ ID.
  --limit
    optional    string    query    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --region_id
    optional    string    query    Region ID.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field. When spec_type is set to atom, the supported sort_key is (meterName, value, charge, spec_type). When spec_type is set to other values, the supported sort_key is (regionName, resourceTypeName, specName, meterValue, charge).
  --start
    optional    string    query    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListVDCMeters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVDCMeters --skeleton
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
    "sort_dir": "value",
    "sort_key": "value",
    "spec_type": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListVDCMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": "ZWB",
  "listStatistics": [
    {
      "atomCharge": "0",
      "azCode": null,
      "azName": "all az",
      "createTime": "2018-01-23 01:07:46",
      "deleteTime": null,
      "domainId": null,
      "endTime": "2018-03-20 16:00:00",
      "flavorCharge": "0",
      "flavorStatistics": [],
      "id": null,
      "regionCode": "shenzhen-region-1",
      "regionName": "south china",
      "resourceId": "5679ad18-6492-4663-a0ff-e3e2d3a41028",
      "resourceName": "kjvdc128",
      "resourceType": "VDC",
      "resourceTypeName": null,
      "startTime": "2017-03-19 16:00:00",
      "state": "used",
      "statistics": [
        {
          "charge": "0.000000",
          "meterId": "4ef3866e-50ac-45f9-b561-5e6aa0275f4d",
          "meterKey": "NFVI-ECS-MEM",
          "meterName": "ECS-MEM-quota:cpu_shares#1000",
          "meterType": "interval",
          "meterUnit": "GB-Hour",
          "time": "0",
          "value": "10.81"
        }
      ],
      "upperVdc": null
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
