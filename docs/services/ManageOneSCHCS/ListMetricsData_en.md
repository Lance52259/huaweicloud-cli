# ListMetricsData

Query cloud service SDRs and synchronize metering data to external systems. Do not call this API concurrently.
Charge prices are based on the cloud service accumulation mode:
1. DURATION: accumulated usage duration. Fee = Usage duration x Usage x Unit price
2. USAGE: accumulated usage. Fee = Usage x Unit price

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/query-metrics-data`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    body    Specifies the tenant ID, which can be specified by a first-level VDC user to query metering data of the tenant.
  --end_time
    required    string    body    Specifies the end time in the format of yyyy-MM-dd HH:mm:ss. The end time must be later than the start time and must meet the query interval. For example, 2023-01-17 10:00:00.
  --period
    required    string    body    Query Period
    1. hourly: The interval between the start time and end time cannot exceed one week, and the time is accurate to hour. Example: 2023-01-10 10:00:00
    2. daily: The interval between the query start time and end time cannot exceed one month, and the time is accurate to calendar days. Example: 2023-01-10 00:00:00
    3. monthly: The interval between the start time and end time cannot exceed one year, and the time is accurate to a calendar month. Example: 2023-01-01 00:00:00
  --region_code
    required    string    body    Region
  --start_time
    required    string    body    Indicates the start time. The format is yyyy-MM-dd HH:mm:ss, for example, 2023-01-10 10:00:00.
  --time_zone
    required    string    body    This interface is used to query the time zone. The server does not support the specified time zone. By default, the time zone of the server is returned.
  --cloud_service_type_code
    optional    string    body    Cloud service type code.
  --limit
    optional    integer    body    Specifies the number of items displayed on each page. The value ranges from 0 to 1000.
  --locale
    optional    string    body    Query language. The default value is en_US.
  --marker
    optional    string    body    Start position of the pagination query. If this parameter is left empty, the query starts from the first page. If you turn pages consecutively, the marker in the previous response is provided.
  --resource_id.[N]
    optional    array<string>    body    Resource ID
  --resource_type_code
    optional    string    body    Specifies the resource type code.
  --upper_vdc_id
    optional    string    body    First-level VDC ID
  --vdc_id
    optional    string    body    Specifies the VDC ID. Metering data of a specified VDC is queried. Either vdc_id or upper_vdc_id must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListMetricsData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListMetricsData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_service_type_code": "value",
    "domain_id": "value",
    "end_time": "value",
    "limit": 1,
    "locale": "value",
    "marker": "value",
    "period": "value",
    "region_code": "value",
    "resource_id": [
      {}
    ],
    "resource_type_code": "value",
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
hcloud ManageOneSCHCS ListMetricsData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": "2023-08-08 00:00:00",
  "marker": "",
  "metrics": [
    {
      "accumulate_mode": "DURATION",
      "az_code": "fsp137.type1",
      "bss_params": "::volume-adb6",
      "cloud_infra_id": "",
      "cloud_service_type_code": "hws.service.type.evs",
      "end_time": "2023-08-07 20:00:00",
      "enterprise_project_id": "",
      "extend_params": "",
      "id": "3777baf4-77be-44cc-b13a-a0c22bf087ce",
      "meter_unit_id": "-1",
      "meter_unit_name": "",
      "price": "100",
      "price_unit": "GB",
      "record_type": "20",
      "region_code": "cn-global-1",
      "resource_display_name": "volume-adb6",
      "resource_id": "c2df0ff4-6a64-4a4d-8d1e-36bea6a54728",
      "resource_spec_code": "IPSAN",
      "resource_type_code": "hws.resource.type.volume",
      "spec_define_id": "52c29f30-3531-4b44-afc4-fb5eba696815",
      "spec_define_name": "IPSAN(IPSAN_SATA)",
      "start_time": "2023-08-07 19:34:50",
      "tag": "",
      "upper_vdc_id": "66e351a6-e196-499c-8fd4-497be8046a0b",
      "usage_duration": "1510",
      "usage_value": "10",
      "user_id": "8ae439ae90df4042944592840e1f005b",
      "vdc_id": "f3a44f11-b069-4385-8a27-022d6d48f93f"
    }
  ],
  "start_time": "2023-08-07 00:00:00",
  "time_zone": "Asia/Shanghai",
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
