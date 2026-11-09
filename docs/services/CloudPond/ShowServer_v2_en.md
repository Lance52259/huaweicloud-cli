# ShowServer

This API is used to query details about a server.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSit

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/servers/{{server_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --server_id
    required    string    path    Server ID
```

## Examples

```bash
hcloud CloudPond ShowServer/v2 --cli-profile=profileName --domain_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  server.id
    string    Resource ID.
  server.domain_id
    string    Account ID
  server.edge_site_id
    string    Site ID
  server.name
    string    Name
  server.status
    string    - **PENDING_PAYMENT**: Pending payment
    - **DELIVERING**: Delivering
    - **USING**: Using
  server.offering_id
    string    Offering ID
  server.spec.id
    string    Server specification ID.
  server.spec.name
    string    Server specification name
  server.spec.server_type
    string    Server type.
    **COMPUTE**: compute server
    **NETWORK**: network server
    **BLOCK_STORAGE**: disk storage server
  server.spec.flavor_type
    string    Server resource flavor type.
  server.spec.performance_type
    string    Types of server specifications, for example, general computing, cloud desktop, and gateway.
  server.spec.power
    integer    Rack power (w).
  server.spec.unit
    integer    Device height (U spaces).
  server.spec.vcpus
    integer    The number of available vCPU cores.
  server.spec.memory
    integer    Available memory size (GB).
  server.spec.storage_capacity
    integer    Available storage capacity (TiB).
  server.spec.cpu_name
    string    Name
  server.spec.cpu_architecture
    string    CPU architecture
  server.market_options.charge_mode
    string    Billing mode.
    - **prepaid**: yearly/monthly
  server.market_options.prepaid_options.order_id
    string    Order ID
  server.market_options.prepaid_options.product_id
    string    Product ID
  server.market_options.prepaid_options.pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  server.market_options.strategies.[N].status
    string    O&M status:
    - **FREEZE**: frozen
  server.market_options.strategies.[N].scene
    string    Resource operations status:
    **ARREAR**: The account is in arrears.
    **POLICE**: public security.
    **ILLEGAL**: violation scenario.
    **VERIFY**: The resource is frozen because the user fails to pass the real-name authentication.
  server.market_options.strategies.[N].effect
    string    Resource operations:
    **DELETABLE**: deletable
    **UNDELETABLE**: unable to delete
  server.location
    string    -
  server.location.rack_id
    string    Rack ID.
  server.location.start_index
    integer    Start U space.
  server.location.unit
    integer    U spaces.
  server.created_at
    string    Creation time
  server.updated_at
    string    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server": {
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
