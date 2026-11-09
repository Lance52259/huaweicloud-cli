# ShowNetworkDevice

This API is used to query network devices
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSite:getNetworkDevice](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/network-devices/{{network_device_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --network_device_id
    required    string    path    Network device ID
```

## Examples

```bash
hcloud CloudPond ShowNetworkDevice/v2 --cli-profile=profileName --domain_id=value --network_device_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  network_device.id
    string    Network device resource ID
  network_device.domain_id
    string    Account ID
  network_device.edge_site_id
    string    SiteID
  network_device.name
    string    Name
  network_device.status
    string    - **PENDING_PAYMENT**: Pending payment
    - **DELIVERING**: Delivering
    - **USING**: Using
  network_device.offering_id
    string    Offering ID
  network_device.spec.id
    string    Network device specification ID.
  network_device.spec.name
    string    Network device specification name.
  network_device.spec.power
    integer    Device power (W).
  network_device.spec.unit
    integer    Device height (U spaces).
  network_device.spec.performance_type
    string    Usage
  network_device.market_options.charge_mode
    string    Billing mode.
    - **prepaid**: yearly/monthly
  network_device.market_options.prepaid_options.order_id
    string    Order ID
  network_device.market_options.prepaid_options.product_id
    string    Product ID
  network_device.market_options.prepaid_options.pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  network_device.market_options.strategies.[N].status
    string    O&M status:
    - **FREEZE**: frozen
  network_device.market_options.strategies.[N].scene
    string    Resource operations status:
    **ARREAR**: The account is in arrears.
    **POLICE**: public security.
    **ILLEGAL**: violation scenario.
    **VERIFY**: The resource is frozen because the user fails to pass the real-name authentication.
  network_device.market_options.strategies.[N].effect
    string    Resource operations:
    **DELETABLE**: deletable
    **UNDELETABLE**: unable to delete
  network_device.product_info.cloud_service_type
    string    Cloud service type.
  network_device.product_info.resource_type
    string    Resource type.
  network_device.product_info.resource_spec_code
    string    Resource code.
  network_device.location
    string    -
  network_device.location.rack_id
    string    Rack ID.
  network_device.location.start_index
    integer    Start U space.
  network_device.location.unit
    integer    U spaces.
  network_device.created_at
    string    Creation time.
  network_device.updated_at
    string    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network_device": {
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
    "product_info": {
      "cloud_service_type": "hws.service.type.ies",
      "resource_spec_code": "ies.blockstorage.gear1",
      "resource_type": "hws.resource.type.iesvolume"
    },
    "spec": {
      "id": "string",
      "name": "string",
      "performance_type": "string",
      "power": 0,
      "unit": 0
    },
    "status": "PENDING_PAYMENT",
    "updated_at": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
