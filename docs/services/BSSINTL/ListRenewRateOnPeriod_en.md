# ListRenewRateOnPeriod

Customers can query the renewal price of a yearly/monthly resource by criteria on a self-built platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/bills/ratings/period-resources/renew-rate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --period_num
    required    integer    body    Number of periods. Month: 1 to 11 Year: 1 to 3
  --period_type
    required    integer    body    Period type. 2: Month 3: Year
  --resource_ids.[N]
    required    array<string>    body    Resource IDs. Only the primary resource ID is supported. A maximum of 10 resource IDs can be configured.
  --include_relative_resources
    optional    boolean    body    Specifies whether to include associated resources for renewal price querying. false: Not included.true: Included. If this parameter is not included in the request or is set to "", the default value false is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListRenewRateOnPeriod --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListRenewRateOnPeriod --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "include_relative_resources": false,
    "period_num": "1",
    "period_type": "2",
    "resource_ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListRenewRateOnPeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  currency
    string    Currency USD. If the parameter is left blank, USD is used.
  renew_inquiry_results.[N].resource_id
    string    Resource ID. If the request contains the include_relative_resources field, the ID of the associated primary resource will be returned.
  renew_inquiry_results.[N].amount
    string    Renewal price of primary resources and their attached resources. Unit: USD
  official_website_rating_result.official_website_amount
    string    List price. Unit: USD
  official_website_rating_result.installment_official_website_amount
    string    List price for the installment amount. Unit: USD
  official_website_rating_result.installment_period_type
    integer    Installment period type. 2: Month
  optional_discount_rating_results.[N].discount_id
    string    Discount ID.
  optional_discount_rating_results.[N].amount
    string    Final price after the discount Unit: USD. amount= official_website_amount - discount_amount
  optional_discount_rating_results.[N].official_website_amount
    string    List price. Unit: USD
  optional_discount_rating_results.[N].discount_amount
    string    Amount of an available discount, such as commercial discounts, partner discounts, promotion discounts, and coupons. Unit: USD
  optional_discount_rating_results.[N].discount_type
    integer    Discount type. Commercial Discounts:605(Contract commercial discount for transaction with Huawei Cloud.) Partner Discounts:606(Contract commercial discount for transaction with distributors.) Discounts Set by Partner: 607(Discounts set by partners.)
  optional_discount_rating_results.[N].discount_name
    string    Discount name
  optional_discount_rating_results.[N].best_offer
    integer    Optimal discount or not. 0: No (default value)1: YesOptimal discount is a discount selected from the commercial discount and partner discount. The discount with the maximum discount amount is the optimal discount. If the discount amounts are the same, the system uses the commercial discount first. The promotional discount and coupon are not in the calculation of the optimal discount.
  optional_discount_rating_results.[N].installment_official_website_amount
    string    List price for the installment amount.
  optional_discount_rating_results.[N].installment_official_discount_amount
    string    Price after discount for the installment amount.
  optional_discount_rating_results.[N].installment_amount
    string    Transaction price for the installment amount.
  optional_discount_rating_results.[N].installment_period_type
    integer    Installment period type. 2: Month
  fail_resource_infos.[N].error_code
    string    Status code. For details, see Returned Values.
  fail_resource_infos.[N].error_msg
    string    Error description.
  fail_resource_infos.[N].resource_id
    string    Resource ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
