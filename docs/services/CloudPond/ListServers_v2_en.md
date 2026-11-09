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
  --id
    optional    array    query    Filter by ID. Multiple values can be used for query in the format of *id=xxx&id=xxx*.
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --status
    optional    array    query    Query by server status. Multiple values are supported for query.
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
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "status": [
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
  servers.[N].id
    string    Resource ID.
  servers.[N].domain_id
    string    Account ID
  servers.[N].edge_site_id
    string    Site ID
  servers.[N].name
    string    Name
  servers.[N].status
    string    - **PENDING_PAYMENT**: Pending payment
    - **DELIVERING**: Delivering
    - **USING**: Using
  servers.[N].offering_id
    string    Offering ID
  servers.[N].spec.id
    string    Server specification ID.
  servers.[N].spec.name
    string    Server specification name
  servers.[N].spec.server_type
    string    Server type.
    **COMPUTE**: compute server
    **NETWORK**: network server
    **BLOCK_STORAGE**: disk storage server
  servers.[N].spec.flavor_type
    string    Server resource flavor type.
  servers.[N].spec.performance_type
    string    Types of server specifications, for example, general computing, cloud desktop, and gateway.
  servers.[N].spec.power
    integer    Rack power (w).
  servers.[N].spec.unit
    integer    Device height (U spaces).
  servers.[N].spec.vcpus
    integer    The number of available vCPU cores.
  servers.[N].spec.memory
    integer    Available memory size (GB).
  servers.[N].spec.storage_capacity
    integer    Available storage capacity (TiB).
  servers.[N].spec.cpu_name
    string    Name
  servers.[N].spec.cpu_architecture
    string    CPU architecture
  servers.[N].market_options.charge_mode
    string    Billing mode.
    - **prepaid**: yearly/monthly
  servers.[N].market_options.prepaid_options.order_id
    string    Order ID
  servers.[N].market_options.prepaid_options.product_id
    string    Product ID
  servers.[N].market_options.prepaid_options.pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  servers.[N].market_options.strategies.[N].status
    string    O&M status:
    - **FREEZE**: frozen
  servers.[N].market_options.strategies.[N].scene
    string    Resource operations status:
    **ARREAR**: The account is in arrears.
    **POLICE**: public security.
    **ILLEGAL**: violation scenario.
    **VERIFY**: The resource is frozen because the user fails to pass the real-name authentication.
  servers.[N].market_options.strategies.[N].effect
    string    Resource operations:
    **DELETABLE**: deletable
    **UNDELETABLE**: unable to delete
  servers.[N].location
    string    -
  servers.[N].location.rack_id
    string    Rack ID.
  servers.[N].location.start_index
    integer    Start U space.
  servers.[N].location.unit
    integer    U spaces.
  servers.[N].created_at
    string    Creation time
  servers.[N].updated_at
    string    Update time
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
