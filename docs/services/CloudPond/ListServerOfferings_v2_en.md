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
  --pay_mode.[N]
    optional    array<string>    query    Billing mode
  --period_num.[N]
    optional    array<integer>    query    Purchase duration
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
    "pay_mode.[N]": [
      "value1"
    ],
    "period_num.[N]": [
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
  offerings
    array    Offering list.
  offerings.id
    string    The server offering ID.
  offerings.product_info
    string    -
  offerings.product_info.cloud_service_type
    string    Cloud service type.
  offerings.product_info.resource_spec_code
    string    Resource code.
  offerings.product_info.resource_type
    string    Resource type.
  offerings.sale_cycles
    array    -
  offerings.sale_cycles.pay_mode
    string    -
  offerings.sale_cycles.period_num
    integer    The number of sales cycles.
  offerings.sale_cycles.period_type
    string    -
  offerings.scene_code
    string    Sales scenario code.
  offerings.spec
    string    -
  offerings.spec.cpu_architecture
    string    CPU architecture
  offerings.spec.cpu_name
    string    Name
  offerings.spec.flavor_type
    string    Server resource flavor type.
  offerings.spec.id
    string    Server specification ID.
  offerings.spec.memory
    integer    Available memory size (GB).
  offerings.spec.name
    string    Server specification name
  offerings.spec.performance_type
    string    Types of server specifications, for example, general computing, cloud desktop, and gateway.
  offerings.spec.power
    integer    Rack power (w).
  offerings.spec.server_type
    string    -
  offerings.spec.storage_capacity
    integer    Available storage capacity (TiB).
  offerings.spec.unit
    integer    Device height (U spaces).
  offerings.spec.vcpus
    integer    The number of available vCPU cores.
  offerings.status
    string    -
  offerings.zone_code
    string    Area code, which indicates that devices can be purchased and deployed in this area.
  page_info
    string    -
  page_info.current_count
    integer    Number of records on the current page
  page_info.next_marker
    string    Next page marker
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
