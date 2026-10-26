# ListBillingItems

Query the list of billing items.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/billing-items`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    required    string    header    Indicates the language.
  --region_id
    required    string    query    Indicates the region ID.
  --display_name
    optional    string    query    Indicates the billable item name.
  --domain_id
    optional    string    query    Indicates the domain ID.
  --limit
    optional    integer    query    Indicates the maximum number of records that can be displayed on each page. The value ranges from 1 to 100. When this parameter is not passed, the default response is 1000 records.
  --name
    optional    string    query    Indicates the specification name.
  --resource_type_code
    optional    string    query    Resource Type Code
  --sort_dir
    optional    string    query    Indicates the sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Indicates the sorting field.
  --start
    optional    integer    query    Indicates the start position of a pagination query. The value ranges from 0 (default) to 2147483646.
  --status
    optional    string    query    Whether to enable.
  --time_zone
    optional    string    query    Indicates the time zone. If this parameter is not passed, the default return value is the UTC time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListBillingItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListBillingItems --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "display_name": "value",
    "domain_id": "value",
    "limit": 1,
    "name": "value",
    "region_id": "value",
    "resource_type_code": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "status": "value",
    "time_zone": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListBillingItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "billing_items": [
    {
      "cloud_infra_id": "",
      "cur_effective_time": "2025-06-26 07:00:00",
      "cur_rate_value_hour": "2.91",
      "cur_rate_value_month": "30",
      "cur_unit_id": "10",
      "description": "",
      "display_name": "IPSAN(IPSAN_SATA)",
      "id": "e32560f9-40d2-4a32-be5c-6294e9ae310a",
      "is_active": true,
      "name": "IPSAN",
      "plan_effective_time": "2025-06-26 07:00:00",
      "plan_rate_value_hour": "2.91",
      "plan_rate_value_month": "50",
      "plan_unit_id": "10",
      "region_id": "",
      "resource_type_code": "hws.resource.type.volume",
      "unit_options": [
        {
          "default": true,
          "express": "",
          "id": "10",
          "metric_id": "10",
          "unit": "GB"
        },
        {
          "default": false,
          "express": "usage/(1024*1024)",
          "id": "10000000",
          "metric_id": "10",
          "unit": "MB"
        }
      ]
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
