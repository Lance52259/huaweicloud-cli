# ShowAtomDetail

Query metering metric details. (If there are more than 1 million data records, you are advised to set region_id.)

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/metrics/atom/detail`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Language information.
  --end_time
    required    string    body    End time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --local
    required    string    body    Language displayed on the GUI. The value can be zh_CN (Chinese) or en_US (English).
  --meter_id
    required    string    body    ID of a metering metric.
  --start_time
    required    string    body    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --tenant_id
    required    string    body    VDC ID.
  --tenant_type
    required    string    body    Tenant type. The value can be upperVDC, delUpperVDC, resTenant, delResTenant, vdcMgmt, delVdcMgmt, project, and enterProj.
  --time_zone
    required    string    body    Time zone information, for example, Asia/Shanghai.
  --az_id
    optional    string    body    AZ ID.
  --is_need_count
    optional    boolean    body    Whether the total number is required.
  --limit
    optional    integer    body    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --region_id
    optional    string    body    Region ID.
  --sort_dir
    optional    string    body    Sorting mode. The value can be asc or desc. The default value is asc.
  --sort_key
    optional    string    body    Sorting field. The value can be startTime, endTime, durTime, meterUsage, meterValue, resourceName, charge, and rateValue. The default value is startTime.
  --start
    optional    integer    body    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ShowAtomDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowAtomDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "az_id": "value",
    "end_time": "value",
    "is_need_count": true,
    "limit": 1,
    "local": "value",
    "meter_id": "value",
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "start_time": "value",
    "tenant_id": "value",
    "tenant_type": "value",
    "time_zone": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ShowAtomDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meterDetails": [
    {
      "charge": "1.555555",
      "durTime": "310725",
      "endTime": "2018-01-07 18:00:00.0",
      "id": null,
      "meterUsage": "1",
      "meterValue": "86.31",
      "meterWays": "hour",
      "rateValue": "10.000000/GB-hours",
      "regionName": "dmlxp",
      "resourceId": "a33ffa33-60b7-494a-802c-285ee48009e7",
      "resourceName": "ljt_user",
      "resourceTypeName": "ecs",
      "startTime": "2018-01-04 03:41:15.0",
      "useTime": "0.15 hours"
    }
  ],
  "meterName": "ECS-CPU",
  "meterType": "interval",
  "meterUnit": "Number-Hour",
  "total": 21
}
```

## Common Error Codes

No built-in error code data for this service.
