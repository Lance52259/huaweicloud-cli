# EstimateDesktopPoolResize

Queries the price for changing the specifications of yearly/monthly desktop pools in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pool/periodic/inquiry/resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --
    optional    string    body    -
  --desktop_ids.[N]
    optional    array<string>    body    IDs of yearly/monthly desktops. Common desktop IDs and pooled desktop IDs cannot coexist.
  --desktop_pool_id
    optional    string    body    Desktop pool ID. If both **desktop_pool_id** and **desktop_ids** are set, the value of **desktop_ids** is used. The two parameters cannot be empty at the same time.
  --handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --product_id
    optional    string    body    Product ID of the target specifications.
  --promotion_plan_id
    optional    string    body    Promotion plan ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace EstimateDesktopPoolResize --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace EstimateDesktopPoolResize --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "": "value",
    "desktop_ids": [
      {}
    ],
    "desktop_pool_id": "string",
    "handle_type": "ONLY_FOR_EXPAND",
    "product_id": "string",
    "promotion_plan_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace EstimateDesktopPoolResize --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_upgrade
    boolean    Whether the specifications are upgraded.
  batch_inquiry_rsp_when_upgrade.currency
    string    Currency, for example, USD.
  batch_inquiry_rsp_when_upgrade.extend_params
    string    Extended parameter.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result
    object    Basic rating result.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.amount
    number    Total order amount, that is, the final order amount after discount (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.official_website_amount
    number    List price (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.original_amount
    number    Original total order amount, that is, the total order amount before discount (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.official_website_discount_amount
    number    List price discount (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.optional_discount_amount
    number    Discount available (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.discount_amount
    number    Total discount (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.per_amount
    number    Total installment amount, which is available only when the installment period types of the products for batch price query are the same.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.per_discount_amount
    number    Discount of the total installment amount (**perDiscountAmount** = **perOriginalAmount** – **perAmount**).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.per_original_amount
    number    Original price of the total installment amount.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.per_period_type
    integer    Installment period type. **2**: monthly; **4**: hourly.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.measure_id
    integer    Measurement unit.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].id
    string    ID in the request body.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].product_id
    string    Product ID.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].amount
    number    Total amount, that is, the final amount after discount (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].discount_amount
    number    Discount (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].original_amount
    number    Original total amount, that is, the total amount before discount (reserved instances include only the prepaid part).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].official_website_amount
    number    List price (This field is not available for all APIs. Reserved instances include only the prepaid part.)
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].official_website_discount_amount
    number    List price discount (This field is not available for all APIs. Reserved instances include only the prepaid part.)
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].optional_discount_amount
    number    Available discount, including commercial discount, partner discount, promotion discount, and coupon discount. (This field is not available for all APIs. Reserved instances include only the prepaid part.)
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_amount
    number    Total installment amount, which is available only when the installment period types of the products for batch price query are the same.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_discount_amount
    number    Discount of the total installment amount (**perDiscountAmount** = **perOriginalAmount** – **perAmount**).
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_original_amount
    number    Original price of the total installment amount.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_official_website_amount
    number    List price for the installment payment amount.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_official_website_discount_amount
    number    List price discount of the installment amount, that is, **perOfficialWebsiteDiscountAmount** = **perOriginalAmount** – **perOfficialWebsiteAmount**.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_optional_discount_amount
    number    Available discount of the installment amount, including commercial discount, partner discount, promotion discount, and coupon discount. **perOptionalDiscountAmount** = **perOfficialWebsiteAmount** – **perAmount**.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_period_type
    integer    Installment period type. **2**: monthly; **4**: hourly.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].measure_id
    integer    Measurement unit.
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].extend_params
    string    Extended parameter.
  batch_inquiry_rsp_when_upgrade.optional_discount_rating_results.[N]
    array<string>    Result.
  batch_inquiry_rsp_when_downgrade.ret_code
    string    Return code, which is fixed to **0**.
  batch_inquiry_rsp_when_downgrade.error_txt
    string    Returned information.
  batch_inquiry_rsp_when_downgrade.amount
    number    Total amount, that is, the final amount after discount (including the total amount of refunded cash, cash coupons, and stored-value cards when specifications are downgraded).
  batch_inquiry_rsp_when_downgrade.coupon_results.[N].coupon_id
    string    Coupon ID.
  batch_inquiry_rsp_when_downgrade.coupon_results.[N].coupon_type
    string    Coupon type. **302**: cash coupon; **303**: stored-value card.
  batch_inquiry_rsp_when_downgrade.coupon_results.[N].amount
    number    Refunded amount using a coupon.
  batch_inquiry_rsp_when_downgrade.coupon_results.[N].measure_id
    integer    Measurement unit. '
  batch_inquiry_rsp_when_downgrade.discount_amount
    number    Discounted amount.
  batch_inquiry_rsp_when_downgrade.original_amount
    number    Original amount, that is, the total amount before a discount.
  batch_inquiry_rsp_when_downgrade.measure_id
    integer    Measurement unit ID.
  batch_inquiry_rsp_when_downgrade.currency
    string    Currency unit code (compliant with the ISO 4217 standard).
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].id
    string    ID, which must be unique for each price query.
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].product_id
    string    ID of the product after the change.
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].amount
    number    Total amount, that is, the final amount after discount (including the total amount of refunded cash, cash coupons, and stored-value cards when specifications are downgraded).
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].coupon_results.[N].coupon_id
    string    Coupon ID.
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].coupon_results.[N].coupon_type
    string    Coupon type. **302**: cash coupon; **303**: stored-value card.
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].coupon_results.[N].amount
    number    Refunded amount using a coupon.
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].coupon_results.[N].measure_id
    integer    Measurement unit. '
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].discount_amount
    number    Discounted amount.
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].original_amount
    number    Original amount, that is, the total amount before a discount.
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].measure_id
    integer    Measurement unit ID.
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].extend_params
    string    Extended parameter.
  batch_inquiry_rsp_when_downgrade.extend_params
    string    Extended parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "batch_inquiry_rsp_when_downgrade": {
    "amount": 0,
    "coupon_results": [
      {
        "amount": 0,
        "coupon_id": "string",
        "coupon_type": "string",
        "measure_id": 0
      }
    ],
    "currency": "string",
    "discount_amount": 0,
    "error_txt": "string",
    "extend_params": "string",
    "measure_id": 0,
    "original_amount": 0,
    "product_rating_result": [
      {
        "amount": 0,
        "coupon_results": [
          {
            "amount": 0,
            "coupon_id": "string",
            "coupon_type": "string",
            "measure_id": 0
          }
        ],
        "discount_amount": 0,
        "extend_params": "string",
        "id": "string",
        "measure_id": 0,
        "original_amount": 0,
        "product_id": "string"
      }
    ],
    "ret_code": "string"
  },
  "batch_inquiry_rsp_when_upgrade": {
    "currency": "string",
    "extend_params": "string",
    "official_website_rating_result": {
      "amount": 0,
      "discount_amount": 0,
      "measure_id": 0,
      "official_website_amount": 0,
      "official_website_discount_amount": 0,
      "optional_discount_amount": 0,
      "original_amount": 0,
      "per_amount": 0,
      "per_discount_amount": 0,
      "per_original_amount": 0,
      "per_period_type": 0,
      "product_rating_results": [
        {
          "amount": 0,
          "discount_amount": 0,
          "extend_params": "string",
          "id": "string",
          "measure_id": 0,
          "official_website_amount": 0,
          "official_website_discount_amount": 0,
          "optional_discount_amount": 0,
          "original_amount": 0,
          "per_amount": 0,
          "per_discount_amount": 0,
          "per_official_website_amount": 0,
          "per_official_website_discount_amount": 0,
          "per_optional_discount_amount": 0,
          "per_original_amount": 0,
          "per_period_type": 0,
          "product_id": "string"
        }
      ]
    },
    "optional_discount_rating_results": [
      {
        "amount": 0,
        "best_offer": 0,
        "discount_amount": 0,
        "discount_id": "string",
        "discount_name": "string",
        "discount_ratio": 0,
        "discount_type": 0,
        "measure_id": 0,
        "official_website_amount": 0,
        "official_website_discount_amount": 0,
        "optional_discount_amount": 0,
        "original_amount": 0,
        "per_amount": 0,
        "per_discount_amount": 0,
        "per_official_website_amount": 0,
        "per_official_website_discount_amount": 0,
        "per_optional_discount_amount": 0,
        "per_original_amount": 0,
        "per_period_type": 0,
        "product_rating_results": [
          {
            "amount": 0,
            "discount_amount": 0,
            "extend_params": "string",
            "id": "string",
            "measure_id": 0,
            "official_website_amount": 0,
            "official_website_discount_amount": 0,
            "optional_discount_amount": 0,
            "original_amount": 0,
            "per_amount": 0,
            "per_discount_amount": 0,
            "per_official_website_amount": 0,
            "per_official_website_discount_amount": 0,
            "per_optional_discount_amount": 0,
            "per_original_amount": 0,
            "per_period_type": 0,
            "product_id": "string"
          }
        ],
        "promotion_info": "string",
        "same_ratio_flag": 0
      }
    ]
  },
  "is_upgrade": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
