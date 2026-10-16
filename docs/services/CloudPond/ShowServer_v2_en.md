# ShowServer

This API is used to query details about a server.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSit

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/servers/{{server_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server
    string    -
  server.created_at
    string    Creation time
  server.domain_id
    string    Account ID
  server.edge_site_id
    string    Site ID
  server.id
    string    Resource ID.
  server.location
    string    -
  server.location.rack_id
    string    Rack ID.
  server.location.start_index
    integer    Start U space.
  server.location.unit
    integer    U spaces.
  server.market_options
    string    -
  server.market_options.charge_mode
    string    -
  server.market_options.prepaid_options
    string    -
  server.market_options.prepaid_options.order_id
    string    Order ID
  server.market_options.prepaid_options.pay_mode
    string    -
  server.market_options.prepaid_options.product_id
    string    Product ID
  server.market_options.strategies
    array    The list of sales policies.
  server.market_options.strategies.effect
    string    -
  server.market_options.strategies.scene
    string    -
  server.market_options.strategies.status
    string    -
  server.name
    string    Name
  server.offering_id
    string    Offering ID
  server.spec
    string    -
  server.spec.cpu_architecture
    string    CPU architecture
  server.spec.cpu_name
    string    Name
  server.spec.flavor_type
    string    Server resource flavor type.
  server.spec.id
    string    Server specification ID.
  server.spec.memory
    integer    Available memory size (GB).
  server.spec.name
    string    Server specification name
  server.spec.performance_type
    string    Types of server specifications, for example, general computing, cloud desktop, and gateway.
  server.spec.power
    integer    Rack power (w).
  server.spec.server_type
    string    -
  server.spec.storage_capacity
    integer    Available storage capacity (TiB).
  server.spec.unit
    integer    Device height (U spaces).
  server.spec.vcpus
    integer    The number of available vCPU cores.
  server.status
    string    -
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
