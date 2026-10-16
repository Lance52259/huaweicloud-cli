# ListOrderDiscounts

A customer can query available discounts when paying an order on the partner sales platform.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>No discount is available to reseller customers.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/orders/customer-orders/order-discounts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --order_id
    required    string    query    Order ID.
```

## Examples

```bash
hcloud BSSINTL ListOrderDiscounts --cli-profile=profileName --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  discounts.[N].discount_id
    string    ID of the available order discount. To use a discount, enter the value of this parameter when paying an order.
  discounts.[N].discount_value
    string    Discount percentage or reduction. Leave this parameter empty if the discount model is set to 1.
  discounts.[N].discount_type
    integer    Discount type. The options are as follows: 0: promotion discount1: contract discount2: commercial discount3: discount granted by a partner609: discount for adjusting an order price
  discounts.[N].orders.[N].order_id
    string    ID of the order that can use discounts.
  discounts.[N].orders.[N].order_line_items.[N].order_line_item_ids.[N]
    array<string>    List of the IDs of the combined order items that can use the same discount. Order items with the same product, same specifications (for linear products), and same final price (for example, price adjustment for a featured product) will be combined.
  discounts.[N].orders.[N].order_line_items.[N].discount_mode
    integer    Available discount model of an order. 0: discount1: buy-it-now price2: reduction for specific amount
  discounts.[N].orders.[N].order_line_items.[N].discount_amount
    number    Discount amount of an order, that is, the deducted amount.
  discounts.[N].orders.[N].order_line_items.[N].discount_ratio
    number    Discount ratio of an order.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "discounts": [
    {
      "discount_id": "PDP2011260815047721TYT48G0BA02EI",
      "discount_type": 0,
      "discount_value": "0.9",
      "orders": [
        {
          "order_id": "CS2011091132EMKL9",
          "order_line_items": [
            {
              "discount_amount": null,
              "discount_mode": 0,
              "discount_ratio": 0.9,
              "order_line_item_ids": [
                "CS2011091132EMKL9-000002"
              ]
            },
            {
              "discount_amount": null,
              "discount_mode": 0,
              "discount_ratio": 0.9,
              "order_line_item_ids": [
                "CS2011091132EMKL9-000001"
              ]
            }
          ]
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
