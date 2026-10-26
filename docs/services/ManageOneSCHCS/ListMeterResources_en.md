# ListMeterResources

Querying Metering Resource Information

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/list-resource-instances`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    optional    string    body    Specifies the tenant ID, which can be specified by a first-level VDC user to query metering data of the tenant.
  --end_time
    optional    string    body    Specifies the query end time in the format of yyyy-MM-dd HH:mm:ss. The end time must be later than the start time, for example, end_time=2023-02-10 10:30:00.
  --limit
    optional    integer    body    Specifies the number of items displayed on each page. The value ranges from 0 to 1000.
  --marker
    optional    string    body    Start position of the pagination query. If this parameter is left empty, the query starts from the first page. If you turn pages consecutively, the marker in the previous response is provided.
  --meter_unit_id.[N]
    optional    array<string>    body    Measurement unit ID. A maximum of 20 measurement units are supported.
  --project_id.[N]
    optional    array<string>    body    Resource space ID. A maximum of 20 resource spaces are supported.
  --region_code
    optional    string    body    Region
  --resource_display_name
    optional    string    body    Resource instance name.
  --resource_type_code.[N]
    optional    array<string>    body    Cloud resource type code. A maximum of 100 cloud services are supported.
  --start_time
    optional    string    body    Specifies the start time of the query. The format is yyyy-MM-dd HH:mm:ss, for example, start_time=2023-01-10 10:30:00.
  --time_zone
    optional    string    body    Query the time zone. If the time zone is empty, the server time zone is used by default.
  --upper_vdc_id
    optional    string    body    First-level VDC ID
  --vdc_id
    optional    string    body    This interface is used to query metering resources of a specified VDC.
    If VDC_ID is left blank, all metering resources of the tenant are queried. If VDC_ID is specified, metering resources of a specified VDC are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListMeterResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListMeterResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_id": "value",
    "end_time": "value",
    "limit": 1,
    "marker": "value",
    "meter_unit_id": [
      {}
    ],
    "project_id": [
      {}
    ],
    "region_code": "value",
    "resource_display_name": "value",
    "resource_type_code": [
      {}
    ],
    "start_time": "value",
    "time_zone": "value",
    "upper_vdc_id": "value",
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListMeterResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "marker": "",
  "resources": [
    {
      "az_code": "fsp137.type1",
      "bss_params": "::volume-adb6",
      "cloud_infra_id": "",
      "cloud_service_type_code": "hws.service.type.evs",
      "end_time": "2023-08-07 20:00:00",
      "enterprise_project_id": "",
      "id": "3777baf4-77be-44cc-b13a-a0c22bf087ce",
      "meter_unit_id": "-1",
      "meter_unit_name": "",
      "order_by": 614517,
      "record_type": "20",
      "region_code": "cn-global-1",
      "resource_display_name": "volume-adb6",
      "resource_id": "c2df0ff4-6a64-4a4d-8d1e-36bea6a54728",
      "resource_spec_code": "IPSAN",
      "resource_type_code": "hws.resource.type.volume",
      "start_time": "2023-08-07 19:34:50",
      "tag": "",
      "upper_vdc_id": "66e351a6-e196-499c-8fd4-497be8046a0b",
      "user_id": "8ae439ae90df4042944592840e1f005b",
      "vdc_id": "f3a44f11-b069-4385-8a27-022d6d48f93f"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
