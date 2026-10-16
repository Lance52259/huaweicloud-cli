# FreezeSubCustomers

A partner can freeze an account of a customer associated with the partner by reseller model.


Visit  [Freezing a Customer Account](https://support.huaweicloud.com/intl/en-us/api-bpconsole/mc_00027.html)  to learn about how to freeze a customer account.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/sub-customers/freeze`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --customer_ids.[N]
    required    array<string>    body    IDs of customers whose accounts are to be frozen. You can call the API in Querying Customers to obtain the customer ID.
  --reason
    required    string    body    Account freezing reason.
  --freeze_type
    optional    string    body    Freezing type.ACCOUNT: Indicates that the account will be frozen.ACCOUNT_AND_RESOURCE: Indicates that both the account and resources in the account will be frozen.
  --indirect_partner_id
    optional    string    body    Reseller ID. For details about how to obtain the ID, see Querying the List of Huawei Cloud Resellers. This parameter is mandatory for querying the list of customers of a Huawei Cloud reseller.
```

## Examples

1. Run `hcloud BSSINTL FreezeSubCustomers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL FreezeSubCustomers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "customer_ids": [
      {}
    ],
    "freeze_type": "value",
    "indirect_partner_id": "value",
    "reason": "value"
  }
}
```

```bash
hcloud BSSINTL FreezeSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_details.[N].error_code
    string    Error code. For details, see Returned Values. The returned status code is 200.
  error_details.[N].error_msg
    string    Error message.
  error_details.[N].id
    string    ID. This parameter corresponds to customer_ids.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_details": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
