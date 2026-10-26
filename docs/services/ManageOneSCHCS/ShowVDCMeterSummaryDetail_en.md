# ShowVDCMeterSummaryDetail

Query VDC resource metering details as a VDC administrator.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/vdcs/{{vdc_id}}/meters-summary/detail`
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
  --resource_type
    required    string    query    Resource type.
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
  --resource_name
    optional    string    query    Resource name. Fuzzy query is supported.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field.
  --start
    optional    string    query    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ShowVDCMeterSummaryDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummaryDetail --skeleton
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
    "region_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummaryDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": null,
  "listStatistics": [
    {
      "atomCharge": null,
      "azCode": "no_az",
      "azName": "no_az",
      "createTime": null,
      "deleteTime": null,
      "domainId": null,
      "endTime": "2018-03-20 16:00:00",
      "flavorCharge": null,
      "flavorStatistics": [],
      "id": "9c740ac5-ded2-447d-82f1-7d746d239940::cyjIelb0314-1-test-------",
      "regionCode": "cn-global-1",
      "regionName": "TEST region",
      "resourceId": "9c740ac5-ded2-447d-82f1-7d746d239940",
      "resourceName": "cyjIelb0314-1-test-------",
      "resourceType": "hws.resource.type.lbaas",
      "resourceTypeName": "ELB",
      "startTime": "2017-03-19 16:00:00",
      "state": null,
      "statistics": [
        {
          "charge": "0.000000",
          "meterId": "49952990-3c8b-4390-a62e-369483bf8313",
          "meterKey": "ELB",
          "meterName": "ELB-Number",
          "meterType": "interval",
          "meterUnit": "Number-Hour",
          "time": "46800",
          "value": "13.00"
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
