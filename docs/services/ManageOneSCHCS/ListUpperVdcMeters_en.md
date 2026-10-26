# ListUpperVdcMeters

The operation administrator queries the tenant metering summary information. (If there are more than 1 million data records, you are advised to set region_id.)

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/meters`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Language information.
  --end_time
    required    string    query    End time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --history
    required    boolean    query    Whether a tenant has been deleted. The value true indicates deleted, and the value false indicates in use.
  --locale
    required    string    query    Language displayed on the GUI. The value can be zh_CN (Chinese) or en_US (English).
  --start_time
    required    string    query    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --time_zone
    required    string    query    Time zone information.
  --az_id
    optional    string    query    AZ ID.
  --limit
    optional    string    query    Maximum number of records displayed on each page. The default value is 100, and the value range is as follows: 1-100.
  --region_id
    optional    string    query    Region ID.
  --resource_name
    optional    string    query    Tenant name used for a fuzzy query.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field.
  --start
    optional    string    query    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListUpperVdcMeters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListUpperVdcMeters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "az_id": "value",
    "end_time": "value",
    "history": true,
    "limit": "value",
    "locale": "value",
    "region_id": "value",
    "resource_name": "value",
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
hcloud ManageOneSCHCS ListUpperVdcMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": "ZWB",
  "listStatistics": [
    {
      "atomCharge": "0",
      "azCode": null,
      "azName": "All AZ",
      "createTime": "2018-03-18 18:52:20",
      "deleteTime": null,
      "domainId": "9df29e661a45442389fc9d531e967fac",
      "endTime": "2018-03-20 16:00:00",
      "flavorCharge": "0",
      "id": null,
      "regionCode": null,
      "regionName": "All Region",
      "resourceId": "f93e3a2d-f502-4140-a81a-d591a19523c2",
      "resourceName": "kjuser0319",
      "resourceType": "VDC",
      "resourceTypeName": null,
      "startTime": "2017-03-19 16:00:00",
      "state": "used",
      "statistics": [
        {
          "charge": "0",
          "meterId": "f3c5b14c-e461-4e5f-b8fd-15d9337a02a4",
          "meterUnit": "Number-hour",
          "meterValue": "0",
          "regionName": "TEST region",
          "resourceTypeName": "ECS",
          "specName": "cloud_disk"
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
