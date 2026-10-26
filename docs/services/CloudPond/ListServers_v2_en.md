# ListServers

This API is used to query servers.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSite:listServers](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/servers`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --edge_site_id
    optional    string    query    Edge site ID
  --id.[N]
    optional    array<string>    query    Filter by ID. Multiple values can be used for query in the format of *id=xxx&id=xxx*.
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --status.[N]
    optional    array<string>    query    Query by server status. Multiple values are supported for query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudPond ListServers/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListServers/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "edge_site_id": "value",
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "status.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudPond ListServers/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Number of records on the current page
  page_info.next_marker
    string    Next page marker
  servers
    array    Server list.
  servers.created_at
    string    Creation time
  servers.domain_id
    string    Account ID
  servers.edge_site_id
    string    Site ID
  servers.id
    string    Resource ID.
  servers.location
    string    -
  servers.location.rack_id
    string    Rack ID.
  servers.location.start_index
    integer    Start U space.
  servers.location.unit
    integer    U spaces.
  servers.market_options
    string    -
  servers.market_options.charge_mode
    string    -
  servers.market_options.prepaid_options
    string    -
  servers.market_options.prepaid_options.order_id
    string    Order ID
  servers.market_options.prepaid_options.pay_mode
    string    -
  servers.market_options.prepaid_options.product_id
    string    Product ID
  servers.market_options.strategies
    array    The list of sales policies.
  servers.market_options.strategies.effect
    string    -
  servers.market_options.strategies.scene
    string    -
  servers.market_options.strategies.status
    string    -
  servers.name
    string    Name
  servers.offering_id
    string    Offering ID
  servers.spec
    string    -
  servers.spec.cpu_architecture
    string    CPU architecture
  servers.spec.cpu_name
    string    Name
  servers.spec.flavor_type
    string    Server resource flavor type.
  servers.spec.id
    string    Server specification ID.
  servers.spec.memory
    integer    Available memory size (GB).
  servers.spec.name
    string    Server specification name
  servers.spec.performance_type
    string    Types of server specifications, for example, general computing, cloud desktop, and gateway.
  servers.spec.power
    integer    Rack power (w).
  servers.spec.server_type
    string    -
  servers.spec.storage_capacity
    integer    Available storage capacity (TiB).
  servers.spec.unit
    integer    Device height (U spaces).
  servers.spec.vcpus
    integer    The number of available vCPU cores.
  servers.status
    string    -
  servers.updated_at
    string    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  },
  "servers": [
    {
      "created_at": "string",
      "domain_id": "string",
      "edge_site_id": "string",
      "id": "string",
      "location": {
        "rack_id": "string",
        "start_index": 0,
        "unit": 0
      },
      "market_options": {
        "charge_mode": "prepaid",
        "prepaid_options": {
          "order_id": "string",
          "pay_mode": "FULL",
          "product_id": "string"
        },
        "strategies": [
          {
            "effect": "UNDELETABLE",
            "scene": "ARREAR",
            "status": "FREEZE"
          }
        ]
      },
      "name": "string",
      "offering_id": "string",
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
      "status": "PENDING_PAYMENT",
      "updated_at": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
