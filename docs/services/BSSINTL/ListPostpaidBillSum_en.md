# ListPostpaidBillSum

You can query your monthly bills that cover amount due, expenditures, refunds, and adjustments.


For details about how to query monthly bills in the Partner Center, click  [here](https://support.huaweicloud.com/intl/en-us/usermanual-bpconsole/dp_060100.html).


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>The partner bill for each month is generated before 12:00 \(Beijing Time\) on the fifth day of the next month.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/bills/partner-bills/postpaid-bill-summary`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --bill_cycle
    required    string    query    Month when a bill is generated.Format: YYYY-MM
```

## Examples

```bash
hcloud BSSINTL ListPostpaidBillSum --cli-profile=profileName --bill_cycle=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bill_cycle
    string    Month when a bill is generated. This parameter is returned only when the query is successful. Format: YYYY-MM
  initial_amount_due
    number    Amount due (tax included) in a bill. Amount due (output tax included) = Expenditures + Refunds + Adjustments
  consume_amount
    number    Expenditures in a bill.
  refunds
    number    Refunds in a bill.
  adjustments
    number    Partner's adjustments in a billing cycle, for example, arrears write-offs.
  tax_amount
    number    Output tax in a bill, which is not included in the amount due.
  currency
    string    This parameter is returned only when the query is successful. USD
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "adjustments": -20,
  "bill_cycle": "2020-12",
  "consume_amount": 140,
  "currency": "USD",
  "initial_amount_due": 90,
  "refunds": -30,
  "tax_amount": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
