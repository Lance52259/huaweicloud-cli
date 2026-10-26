# ListCloudServiceTopMeters

Query top N cloud services by metering data.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/metrics/cloud-service/topn`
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
  --region_id
    optional    string    body    Region ID.
  --region_type
    optional    string    body    Region type.
  --top_n
    optional    integer    body    Displays the number of top items. The default value is 5.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListCloudServiceTopMeters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListCloudServiceTopMeters --skeleton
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
    "start_time": "value",
    "tenant_id": "value",
    "tenant_type": "value",
    "time_zone": "value",
    "top_n": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListCloudServiceTopMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": "AED",
  "resourceTypeTopStatistics": [
    {
      "charge": "752334.370551",
      "resourceType": "hws.resource.type.volume",
      "resourceTypeName": "{\"zh_CN\":\"EVS\",\"en_US\":\"EVS\"}"
    },
    {
      "charge": "69279.044165",
      "resourceType": "hws.resource.type.vrmevs",
      "resourceTypeName": "{\"zh_CN\":\"EVS(VRM)\",\"en_US\":\"EVS(VRM)\"}"
    }
  ],
  "total": 5,
  "totalCharge": "896858.494431"
}
```

## Common Error Codes

No built-in error code data for this service.
