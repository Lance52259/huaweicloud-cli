# ShowCustomerAccountBalances

This API can be used to query the account balance for a customer.


Customers can view their account balance on the  [Overview](https://account-intl.huaweicloud.com/usercenter/?region=sa-brazil-1&locale=en-us#/userindex/allview)  page in Billing Center.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/accounts/customer-accounts/balances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud BSSINTL ShowCustomerAccountBalances --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  account_balances.[N].account_id
    string    Account ID.
  account_balances.[N].account_type
    integer    Account type. 1. Balance2: Credit5: Bonus 7: Deposit
  account_balances.[N].amount
    number    Account balance.
  account_balances.[N].currency
    string    Currency. The options are as follows: USD
  account_balances.[N].designated_amount
    number    Balance of earmarked funds.
  account_balances.[N].credit_amount
    number    Total credit limit. This field is available only for credit accounts.
  account_balances.[N].measure_id
    integer    Measurement unit. 1: Dollar
  debt_amount
    number    Total amount due.
  measure_id
    integer    Measurement unit. 1: Dollar
  currency
    string    Currency. The options are as follows: USD
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_balances": [
    {
      "account_id": "AT001017264D6E9FF7",
      "account_type": 1,
      "amount": 0,
      "credit_amount": 0,
      "currency": "USD",
      "designated_amount": 0,
      "measure_id": 1
    },
    {
      "account_id": "AT001017264D6EA084",
      "account_type": 5,
      "amount": 0,
      "credit_amount": 0,
      "currency": "USD",
      "designated_amount": 0,
      "measure_id": 1
    }
  ],
  "currency": "USD",
  "debt_amount": 120,
  "measure_id": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
