# ListCloudServiceMeterTrends

Query the metering trend of cloud services.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/metrics/cloud-service/trends`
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
  --resource_type
    required    string    body    Resource type.
  --start_time
    required    string    body    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --tenant_id
    required    string    body    VDC ID.
  --tenant_type
    required    string    body    Tenant type. The value can be upperVDC, delUpperVDC, resTenant, delResTenant, vdcMgmt, delVdcMgmt, project, and enterProj.
  --time_zone
    required    string    body    Time zone information.
  --trend_mode
    required    string    body    Trend display mode.
  --az_id
    optional    string    body    AZ ID.
  --region_id
    optional    string    body    Region ID.
  --region_type
    optional    string    body    Region type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListCloudServiceMeterTrends --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListCloudServiceMeterTrends --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "az_id": "value",
    "end_time": "value",
    "local": "value",
    "region_id": "value",
    "region_type": "value",
    "resource_type": "value",
    "start_time": "value",
    "tenant_id": "value",
    "tenant_type": "value",
    "time_zone": "value",
    "trend_mode": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListCloudServiceMeterTrends --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "trends": [
    {
      "key": "2017-08-01",
      "value": "0"
    },
    {
      "key": "2018-08-01",
      "value": "709873.630274"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
