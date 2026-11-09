# ListServerOfferings

This API is used to query server offerings.

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/server-offerings`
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

Run `hcloud CloudPond ListServerOfferings/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListServerOfferings/v2 --skeleton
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
hcloud CloudPond ListServerOfferings/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  offerings.[N].id
    string    The server offering ID.
  offerings.[N].zone_code
    string    Area code, which indicates that devices can be purchased and deployed in this area.
  offerings.[N].scene_code
    string    Sales scenario code.
  offerings.[N].status
    string    Rack status.
    - **TESTING**: testing
    - **ONSALE**: on sale
    - **SUSPENDED**: discontinued
    - **RETIREMENT**: product retirement
  offerings.[N].spec.id
    string    Server specification ID.
  offerings.[N].spec.name
    string    Server specification name
  offerings.[N].spec.server_type
    string    Server type.
    **COMPUTE**: compute server
    **NETWORK**: network server
    **BLOCK_STORAGE**: disk storage server
  offerings.[N].spec.flavor_type
    string    Server resource flavor type.
  offerings.[N].spec.performance_type
    string    Types of server specifications, for example, general computing, cloud desktop, and gateway.
  offerings.[N].spec.power
    integer    Rack power (w).
  offerings.[N].spec.unit
    integer    Device height (U spaces).
  offerings.[N].spec.vcpus
    integer    The number of available vCPU cores.
  offerings.[N].spec.memory
    integer    Available memory size (GB).
  offerings.[N].spec.storage_capacity
    integer    Available storage capacity (TiB).
  offerings.[N].spec.cpu_name
    string    Name
  offerings.[N].spec.cpu_architecture
    string    CPU architecture
  offerings.[N].product_info.cloud_service_type
    string    Cloud service type.
  offerings.[N].product_info.resource_type
    string    Resource type.
  offerings.[N].product_info.resource_spec_code
    string    Resource code.
  offerings.[N].sale_cycles.[N].pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  offerings.[N].sale_cycles.[N].period_type
    string    Yearly/Monthly type.
    - **year**
  offerings.[N].sale_cycles.[N].period_num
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
  "offerings": [
    {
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
      "scene_code": "string",
      "spec": {
        "cpu_architecture": "string",
        "cpu_name": "string",
        "flavor_type": "string",
        "id": "string",
        "memory": 0,
        "name": "string",
        "performance_type": "string",
        "power": 0,
        "server_type": "COMPUTE",
        "storage_capacity": 0,
        "unit": 0,
        "vcpus": 0
      },
      "status": "TESTING",
      "zone_code": "string"
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
