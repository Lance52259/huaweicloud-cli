# ShowVDCMetersDetail

Query the metering metric details of a specified VDC as a VDC administrator.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/vdcs/{{vdc_id}}/meters/detail`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
    required    string    query    ID of a metering metric.
  --spec_type
    required    string    query    Type of the queried metering metric. The value can be atom (atomic metering) or flavor (specification metering).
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
    optional    string    query    Sorting field.
  --start
    optional    string    query    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ShowVDCMetersDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowVDCMetersDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
    "meter_id": "value",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ShowVDCMetersDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meterDetails": [
    {
      "charge": "0.000000",
      "durTime": "64800",
      "endTime": "2018-03-20 07:00:00",
      "id": null,
      "meterUsage": "10",
      "meterValue": "180.00",
      "rateValue": "0",
      "regionName": null,
      "resourceId": "8b32bee1-2a7d-4dfc-afd7-25057cd9a277",
      "resourceName": "evs-399e",
      "resourceTypeName": null,
      "startTime": "2018-03-19 13:00:00"
    }
  ],
  "meterName": "EVS-kvm-ds",
  "meterType": "sla",
  "meterUnit": "GB-Hour",
  "total": 7
}
```

## Common Error Codes

No built-in error code data for this service.
