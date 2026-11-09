# ListStorageGears

This API returns only the supported storage billing tiers. You can specify the actual storage capacity.

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/storage-gears`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --pay_mode
    optional    array    query    Billing mode
  --period_num
    optional    array    query    Purchase duration
  --zone_code
    optional    string    query    Area code
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudPond ListStorageGears/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListStorageGears/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "pay_mode": [
      "value1"
    ],
    "period_num": [
      "value1"
    ],
    "zone_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudPond ListStorageGears/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  storage_gears.[N].id
    string    Storage tier ID.
  storage_gears.[N].gear
    integer    Storage tier, for example, 35 TB.
  storage_gears.[N].storage_type
    string    Storage type. SAS: high I/O; SSD: ultra-high I/O [VS_SMALL_CAP, VS_MEDIUM_CAP, VS_LARGE_CAP view storage](tag:cmcc)
  storage_gears.[N].product_info.cloud_service_type
    string    Cloud service type.
  storage_gears.[N].product_info.resource_type
    string    Resource type.
  storage_gears.[N].product_info.resource_spec_code
    string    Resource code.
  storage_gears.[N].zone_code
    string    Deployment area.
  storage_gears.[N].sale_cycles.[N].pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  storage_gears.[N].sale_cycles.[N].period_type
    string    Yearly/Monthly type.
    - **year**
  storage_gears.[N].sale_cycles.[N].period_num
    integer    The number of sales cycles.
  page_info.next_marker
    string    Next page marker
  page_info.current_count
    integer    Number of records on the current page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  },
  "storage_gears": [
    {
      "gear": 0,
      "id": "string",
      "product_info": {
        "cloud_service_type": "hws.service.type.ies",
        "resource_spec_code": "ies.blockstorage.gear1",
        "resource_type": "hws.resource.type.iesvolume"
      },
      "sale_cycles": [
        {
          "pay_mode": "FULL",
          "period_num": 0,
          "period_type": "year"
        }
      ],
      "storage_type": "string",
      "zone_code": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
