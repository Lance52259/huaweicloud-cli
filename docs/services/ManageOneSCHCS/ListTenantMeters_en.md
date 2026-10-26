# ListTenantMeters

Query metering data by tenant.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/metrics/tenant`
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
  --tenant_type
    required    string    body    Tenant type. The value can be a first-level VDC ID, deleted first-level VDC ID, tenant ID, or deleted tenant ID.
  --time_zone
    required    string    body    Time zone information, for example, Asia/Shanghai.
  --az_id
    optional    string    body    AZ ID.
  --limit
    optional    integer    body    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --region_id
    optional    string    body    Region ID.
  --region_type
    optional    string    body    Region type.
  --sort_dir
    optional    string    body    Sorting mode. The value can be asc or desc. The default value is asc.
  --sort_key
    optional    string    body    Sorting field. The options are as follows: createTime, deleteTime, and resourceName. The default value is resourceName. tenant_type=upperVDC does not support sorting by deleteTime.
  --start
    optional    integer    body    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
  --tenant_name
    optional    string    body    Tenant name used for a fuzzy query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListTenantMeters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListTenantMeters --skeleton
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
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "start_time": "value",
    "tenant_name": "value",
    "tenant_type": "value",
    "time_zone": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListTenantMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": "AED",
  "listStatistics": [
    {
      "azCode": null,
      "azName": "All Availability Zones",
      "charge": "848042.89193",
      "createTime": "2018-08-10 16:24:26",
      "deleteTime": null,
      "domainId": "d49b09e9384d4d01bd6e1b21c1aefc99",
      "endTime": "2018-08-23 00:00:00",
      "id": null,
      "regionCode": null,
      "regionName": "All Regions",
      "resourceId": "6f7ae39d-3160-4ab8-ad26-1cd289592c7a",
      "resourceName": "aaaa",
      "resourceType": "VDC",
      "resourceTypeName": null,
      "startTime": "2017-08-23 00:00:00",
      "state": "used",
      "upperVdc": null
    }
  ],
  "total": 255
}
```

## Common Error Codes

No built-in error code data for this service.
