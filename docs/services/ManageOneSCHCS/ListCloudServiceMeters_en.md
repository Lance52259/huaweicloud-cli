# ListCloudServiceMeters

Query cloud service metering information.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/metrics/cloud-service`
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
    required    string    body    Tenant ID.
  --tenant_type
    required    string    body    Tenant type. The value can be upperVDC, delUpperVDC, resTenant, delResTenant, vdcMgmt, delVdcMgmt, project, and enterProj.
  --time_zone
    required    string    body    Time zone information.
  --az_id
    optional    string    body    AZ ID.
  --limit
    optional    integer    body    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --region_id
    optional    string    body    Region ID.
  --region_type
    optional    string    body    Region type.
  --resource_type_name
    optional    string    body    Name of a resource type, which can be obtained from the GUI.
  --sort_dir
    optional    string    body    Sorting mode. The value can be asc or desc. The default value is asc.
  --sort_key
    optional    string    body    Sorting field, which can be resourceTypeName, charge, or instanceNumber. The default value is resourceTypeName.
  --start
    optional    integer    body    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListCloudServiceMeters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListCloudServiceMeters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "az_id": "value",
    "end_time": "value",
    "limit": 1,
    "local": "value",
    "region_id": "value",
    "region_type": "value",
    "resource_type_name": "value",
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
hcloud ManageOneSCHCS ListCloudServiceMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "charge": "861671.891930",
  "currency": "AED",
  "resourceTypeStatistics": [
    {
      "charge": "0.000000",
      "instanceNumber": 1,
      "resourceType": "hws.resource.type.pm",
      "resourceTypeName": "{\"zh_CN\":\"BMS\",\"en_US\":\"BMS\"}"
    },
    {
      "charge": "0.000000",
      "instanceNumber": 2,
      "resourceType": "hws.resource.type.nfvivfw",
      "resourceTypeName": "{\"zh_CN\":\"BMS\",\"en_US\":\"Virtual Firewall\"}"
    }
  ],
  "total": 31
}
```

## Common Error Codes

No built-in error code data for this service.
