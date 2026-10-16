# ShowRefundOrderDetails

A customer/partner can query the resources and original orders of the unsubscription amount for an unsubscription order or degrade order on the customer/partner sales platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/orders/customer-orders/refund-orders`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --order_id
    required    string    query    ID of an unsubscription or degrade order.
  --customer_id
    optional    string    query    Customer account ID. This parameter is mandatory when a partner queries customers' amount of unsubscription orders.
  --indirect_partner_id
    optional    string    query    Reseller ID. This parameter is mandatory only when a distributor queries the amount of unsubscription orders of customers associated with its resellers.|
```

## Examples

```bash
hcloud BSSINTL ShowRefundOrderDetails --cli-profile=profileName --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total queries.
  refund_infos.[N].id
    string    Record ID.
  refund_infos.[N].amount
    number    Amount. A negative number indicates the unsubscription amount.A positive amount indicates the consumption amount or the unsubscription handling fee.
  refund_infos.[N].measure_id
    string    Fee unit. 1: 1 Yuan/Dollar
  refund_infos.[N].customer_id
    string    Customer account ID.
  refund_infos.[N].resource_type_code
    string    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types.
  refund_infos.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs.
  refund_infos.[N].resource_type_name
    string    Resource type. For example, the resource type of ECS is Cloud Host.
  refund_infos.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  refund_infos.[N].region_code
    string    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  refund_infos.[N].base_order_id
    string    ID of the original order corresponding to the unsubscription amount, consumption amount, or unsubscription handling fee.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "refund_infos": [
    {
      "amount": -1200,
      "base_order_id": "CS20061811411F8CI",
      "customer_id": "cd1b7080452c410fa2b922baa9b6a408",
      "id": "e9bb1650-0f34-49b8-9628-23d4155abc1c",
      "measure_id": "1",
      "region_code": "ap-southeast-1",
      "resource_type_code": "hws.resource.type.volume",
      "resource_type_name": "Volume",
      "service_type_code": "hws.service.type.ebs",
      "service_type_name": "Elastic Volume Service"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
