# PayOrders

A customer can invoke this API to pay yearly-monthly product orders in the pending payment status.


Customers can follow the instructions described in  [Payment](https://support.huaweicloud.com/intl/en-us/usermanual-billing/en-us_topic_0031512547.html)  to pay yearly/monthly product orders in the pending payment status in Billing Center.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>-   This API supports both monthly settlement and balance payment. Monthly settlement is preferred.

>-   Balance payment includes cash account payment and credit account payment. If both accounts have balance, the cash account payment is preferred.

>-   Restrictions for using a discount and coupon at the same time:

>    -   If the restriction attribute of a coupon contains field  **simultaneousUseWithEmpowerDiscount**  with a value of  **0**, the discount and coupon cannot be used at the same time.

>    -   If the restriction attribute of a coupon contains field  **minConsumeDiscount**  and the values of  **discount\_ratio**  for all the order items are less than the value of  **minConsumeDiscount**, the discount and coupon cannot be used at the same time.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v3/orders/customer-orders/pay`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --order_id
    required    string    body    Order ID. The value is the same as the order_id value in the response message of invoking the API described in Querying Orders or the order_ids value in the response message of API described in Renewing Subscription to Yearly/Monthly Resources.
  --use_coupon
    required    string    body    Whether coupons are used for order payment. If this parameter is set to YES, the coupon_infos field is mandatory. If this parameter is set to NO, the value of coupon_infos is ignored.YES: indicates that the coupons are used for payment.NO: indicates that the coupons are not used for payment.
  --use_discount
    required    string    body    Whether a discount is used for the order payment. If this parameter is set to YES, the discount_infos field is mandatory. If this parameter is set to NO, the value of discount_infos is ignored.YES: indicates that the discount is used for payment.NO: indicates that the discount is not used for payment.
  --coupon_infos.[N].id
    optional    string    body    Coupon ID.
  --coupon_infos.[N].type
    optional    integer    body    Discount type. 300: Discount coupon 301: Promotion coupon 302: Promotion flexi-purchase coupon 303: Promotion stored value card
  --discount_infos.[N].id
    optional    string    body    Discount ID.
  --discount_infos.[N].type
    optional    integer    body    Discount type. 0: promotion discount 1: contract discount 2: commercial discount3: discount granted by a partner 609: discount for adjusting an order price NOTE: Once the discount 609 (discount for adjusting an order price) is used during order payment, the discount must be used and the discount type cannot be changed.
```

## Examples

1. Run `hcloud BSSINTL PayOrders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL PayOrders --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "coupon_infos": [
      {
        "id": "value",
        "type": 1
      }
    ],
    "discount_infos": [
      {
        "id": "value",
        "type": 1
      }
    ],
    "order_id": "value",
    "use_coupon": "value",
    "use_discount": "value"
  }
}
```

```bash
hcloud BSSINTL PayOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
