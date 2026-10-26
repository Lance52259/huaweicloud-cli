# ListCustomerselfResourceRecords

This API can be used to query expenditures of each resource for a customer on the self-built platform.


Postpaid customers who have enabled the monthly settlement can log in to Billing Center to query their resource expenditures by referring to  [Resource Expenditures](https://support.huaweicloud.com/intl/en-us/usermanual-billing/bills_topic_100000061.html), and those who have not enabled the monthly settlement can follow the instructions described in  [Resource Expenditures](https://support.huaweicloud.com/intl/en-us/usermanual-billing/bills_topic_10000161.html)  to query their resource expenditures.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/bills/customer-bills/res-fee-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language. en_US: English zh_CN: Chinese
  --cycle
    required    string    query    Billing cycle of the queried resource consumption records, which is in YYYY-MM format.
  --bill_date_begin
    optional    string    query    Start date for querying the resource consumption records, which is in YYYY-MM-DD format.  NOTE: This parameter value must be in the month specified by parameter cycle. bill_date_begin and bill_date_end must be set at the same time. Otherwise, resources are queried only by cycle.
  --bill_date_end
    optional    string    query    End date for querying the resource consumption records, which is in YYYY-MM-DD format.  NOTE: This parameter value must be in the month specified by parameter cycle.bill_date_begin and bill_date_end must be set at the same time. Otherwise, resources are queried only by cycle.
  --bill_type
    optional    integer    query    Bill type. 1: expenditure-purchase2: expenditure-renewal3: expenditure-change4: refund-unsubscription5: expenditure-use8: expenditure-auto-renewal9: adjustment-compensation 12: Expenditure-hourly billing 14: expenditure-month-end deduction for support plan15: expenditure-tax16: adjustment-deduction17: expenditure-difference amount (min. guaranteed-actual) NOTE: Expenditure-difference amount (min. guaranteed-actual) determines the fees that a customer needs to pay if the customer does not reach the minimum expenditure limit stipulated in the signed contract. This rule is applicable to direct sales customers and referral customers who use postpaid method. 18: expenditure - monthly payment 20: refund-change23: savings plans used 24: refund-changing to Pay-Per-Use 100: refund-unsubscription tax101: adjustment-tax compensation102: adjustment-tax deduction If this parameter is not included in the request parameters or is left empty, it cannot be used as a filter criterion.
  --charge_mode
    optional    string    query    Billing mode. The options are as follows: 1: Yearly/monthly3: Pay-per-use10: Reserved instances11: savings plan If this parameter is not included in the request parameters, it cannot be used as a filter criterion.
  --cloud_service_type
    optional    string    query    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types. If this parameter is not included in the request parameters, it cannot be used as a filter criterion. If this parameter is left empty or is set to "", it can be used as a filter criterion.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. 0: ID of a default project null: Non-project ID. Non-project indicates that enterprise project management is not available for this cloud service. If this parameter is not included in the request parameters, it cannot be used as a filter criterion. If this parameter is left empty or is set to "", it can be used as a filter criterion.
  --include_zero_record
    optional    boolean    query    Whether to return records for which the amount due is 0. true: Yesfalse: No If this parameter is not included in the request parameters or is left empty, it cannot be used as a filter criterion.
  --limit
    optional    integer    query    Maximum number of records in each query. The default value is 10.
  --method
    optional    string    query    Method of querying resource consumption records. oneself: Query the resource consumption records of an enterprise itself.sub_customer: Query the resource consumption records of enterprise's sub-customers.all: Query the resource consumption records of an enterprise and its sub-customers. If this parameter is not included in the request parameters or is left empty, the default value is all. If this parameter is set to all and an enterprise has no customers, the enterprise queries its own resource usage details.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --region
    optional    string    query    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints. If this parameter is not included in the request parameters, it cannot be used as a filter criterion. If this parameter is left empty or is set to "", it can be used as a filter criterion.
  --resource_id
    optional    string    query    Resource ID. If this parameter is not included in the request parameters, it cannot be used as a filter criterion. If this parameter is left empty or is set to "", it can be used as a filter criterion.
  --statistic_type
    optional    integer    query    Statistics type. The default value is 3. 1: By billing cycle 2: By day 3: By details
  --sub_customer_id
    optional    string    query    Enterprise member account ID. If this parameter is set to "", it cannot be used as a filter criterion.  NOTE: This parameter is invalid if method is not set to sub_customer.If method is set to sub_customer, this parameter must be specified.
  --trade_id
    optional    string    query    Order or transaction ID. This parameter indicates an order ID if the bill type is 1, 2, 3, 4, or 8.For other bill types, this parameter indicates a transaction ID that uniquely identifies a fee deduction dimension.For example, this parameter represents bills when fees are deducted at the end of a month. Otherwise, this parameter represents receivables. If this parameter is not included in the request parameters, it cannot be used as a filter criterion. If this parameter is left empty or is set to "", it can be used as a filter criterion.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListCustomerselfResourceRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListCustomerselfResourceRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "bill_date_begin": "value",
    "bill_date_end": "value",
    "bill_type": 1,
    "charge_mode": "value",
    "cloud_service_type": "value",
    "cycle": "value",
    "enterprise_project_id": "value",
    "include_zero_record": true,
    "limit": 1,
    "method": "value",
    "offset": 1,
    "region": "value",
    "resource_id": "value",
    "statistic_type": 1,
    "sub_customer_id": "value",
    "trade_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListCustomerselfResourceRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  fee_records.[N].bill_date
    string    Date when a resource consumption is recorded. Format: YYYY-MM-DD. The value is based on the GMT+08:00 time zone.
  fee_records.[N].bill_type
    integer    Bill type. 1: expenditure-purchase2: expenditure-renewal3: expenditure-change4: refund-unsubscription5: expenditure-use8: expenditure-auto-renewal9: adjustment-compensation14: expenditure-month-end deduction for support plan15: expenditure-tax16: adjustment-deduction17: expenditure-difference amount (min. guaranteed-actual) NOTE: Expenditure-difference amount (min. guaranteed-actual) determines the fees that a customer needs to pay if the customer does not reach the minimum expenditure limit stipulated in the signed contract. This rule is applicable to direct sales customers and referral customers who use postpaid method. 18: expenditure - monthly payment 20: refund-change 23: savings plans used 24: refund-changing to Pay-Per-Use 100: refund-unsubscription tax101: adjustment-tax compensation102: adjustment-tax deduction
  fee_records.[N].customer_id
    string    Account ID of the customer who has consumption records. If a common account or enterprise member account is used to query consumption records, only the ID of the customer itself is displayed.If an enterprise master account is used to query consumption records, the consumption records of its own and its member accounts can be queried. The ID of a master or member account will be displayed.
  fee_records.[N].region
    string    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  fee_records.[N].region_name
    string    Name of a cloud service region, for example, CN North-Beijing1. Obtain the value from the Region column in Regions and Endpoints.
  fee_records.[N].cloud_service_type
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  fee_records.[N].resource_type
    string    Resource type code. For example, the resource type code of ECS is hws.resource.type.vm.
  fee_records.[N].cloud_service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  fee_records.[N].resource_type_name
    string    Resource type. For example, the resource type of ECS is Cloud Host.
  fee_records.[N].effective_time
    string    Start time of using the resource corresponding to the fee. This field is valid only when the resource is billed on a pay-per-use basis. It is reserved for resources billed on a yearly/monthly basis.
  fee_records.[N].expire_time
    string    End time of using the resource corresponding to the fee. This field is valid only when the resource is billed on a pay-per-use basis. It is reserved for resources billed on a yearly/monthly basis.
  fee_records.[N].resource_id
    string    Resource ID.
  fee_records.[N].resource_name
    string    Resource name.
  fee_records.[N].resource_tag
    string    Resource tag.
  fee_records.[N].product_id
    string    Product ID.
  fee_records.[N].product_name
    string    Product name.
  fee_records.[N].product_spec_desc
    string    Product specification description.
  fee_records.[N].sku_code
    string    SKU code, which uniquely identifies the resource specification in a bill.
  fee_records.[N].spec_size
    number    Product size, which is available only for linear products.  NOTE: Linear products are those whose size must be specified during a subscription. For example, you can select 10 GB or 20 GB during a disk subscription.
  fee_records.[N].spec_size_measure_id
    integer    Product size unit, which is available only for linear products. To obtain the unit, call the API in Querying Measurement Units.
  fee_records.[N].trade_id
    string    Order or transaction ID, which is the unique identifier of a fee deduction dimension.
  fee_records.[N].id
    string    Unique ID.
  fee_records.[N].trade_time
    string    Transaction time
  fee_records.[N].enterprise_project_id
    string    Enterprise project ID. 0: ID of a default project null: Non-project ID. Non-project indicates that enterprise project management is not available for this cloud service.
  fee_records.[N].enterprise_project_name
    string    Name of an enterprise project.
  fee_records.[N].charge_mode
    string    Billing mode. The options are as follows: 1: Yearly/monthly3: Pay-per-use10: Reserved instances11: savings plan
  fee_records.[N].order_id
    string    Order ID.  NOTE: This parameter is available only for yearly/monthly resources.
  fee_records.[N].period_type
    string    Period type. The value can be: 19: Year20: Month24: Day25: Hour5: One-off
  fee_records.[N].usage_type
    string    Usage type, which can be obtained by calling the API described in Querying Usage Types.
  fee_records.[N].usage
    number    Resource usage.
  fee_records.[N].usage_measure_id
    integer    Resource usage measurement unit, which can be obtained by calling the API described in Querying Measurement Units.
  fee_records.[N].free_resource_usage
    number    Package usage.
  fee_records.[N].free_resource_measure_id
    integer    Usage measurement unit in a package, which can be obtained by calling the API described in Querying Measurement Units.
  fee_records.[N].ri_usage
    number    Reserved instance usage.
  fee_records.[N].ri_usage_measure_id
    integer    Unit (reserved instance usage).
  fee_records.[N].unit_price
    number    Unit price. Unit price of a pay-per-use product is returned only in the simple pricing scenario. Unit price of a yearly/monthly product is returned only in the following scenarios:Yearly/monthly subscription, renewal, specification downsizing, specification upgrade, and capacity expansionSimple pricing Unit price of a reserved instance is returned only in the following scenarios:Subscription, renewal, specification downsizing, specification upgrade, capacity expansion, and pay-per-useSimple pricing
  fee_records.[N].unit
    string    Unit of the product. The unit of linear products is USD/{linear unit}/month or USD/{linear unit}/hour.The unit of non-linear products is USD/month or USD/hour.  NOTE: The linear unit is the unit of linear products (those come in sizes). For example, the linear unit of the hard disk is GB, and that of the bandwidth is Mbit/s.
  fee_records.[N].official_amount
    number    List price, which is the sales price of a product with no commercial discounts and promotion discounts used on the HUAWEI CLOUD official website.
  fee_records.[N].discount_amount
    number    Discount, which is offered to customers when they use cloud services, for example, commercial discounts, partner-granted discounts, and promotional discount.
  fee_records.[N].amount
    number    Amount, which is the money a customer should pay for used cloud services after discounts (including cash coupons) are used. It is accurate to eight decimal places.  NOTE: The value of amount is equal to the sum of the values of cash_amount, credit_amount, coupon_amount, flexipurchase_coupon_amount, stored_card_amount, bonus_amount, debt_amount, and adjustment_amount.
  fee_records.[N].cash_amount
    number    Amount paid in cash.
  fee_records.[N].credit_amount
    number    Amount paid using the credit.
  fee_records.[N].coupon_amount
    number    Amount paid using the cash coupon.
  fee_records.[N].flexipurchase_coupon_amount
    number    Amount paid using the flexi-purchase coupon.
  fee_records.[N].stored_card_amount
    number    Amount paid using the values-stored card.
  fee_records.[N].bonus_amount
    number    Bonus payment amount (used for the bonus that is not cleared on the live network).
  fee_records.[N].debt_amount
    number    Debt.
  fee_records.[N].adjustment_amount
    number    Adjustment amount.
  fee_records.[N].measure_id
    integer    Unit. 1: Dollar
  fee_records.[N].formula
    string    Formula for calculating the actual payment amount. Currently, only the following scenarios are involved:Simple pricing for pay-per-use resources,Linear pricing for pay-per-use resources,Simple pricing for yearly/monthly subscriptions and renewals,Linear pricing for yearly/monthly subscriptions and renewals,NOTE:The actual payment amount is equal to the difference between amount and coupon_amount.
  fee_records.[N].sub_service_type_code
    string    This parameter is reserved.
  fee_records.[N].sub_service_type_name
    string    This parameter is reserved.
  fee_records.[N].sub_resource_type_code
    string    This parameter is reserved.
  fee_records.[N].sub_resource_type_name
    string    This parameter is reserved.
  fee_records.[N].sub_resource_id
    string    This parameter is reserved.
  fee_records.[N].sub_resource_name
    string    This parameter is reserved.
  fee_records.[N].consume_time
    string    Expenditure time
  fee_records.[N].relative_order_id
    string    ID of the order included in a combined order
  fee_records.[N].account_name
    string    Login name of a spending customer. If a common account or enterprise member account is used to query consumption records, only the login name of the customer itself is displayed. If an enterprise master account is used to query consumption records, the consumption records of its own and its member accounts can be queried. The login name of a master or member account will be displayed. The login name of the master account will be displayed for the expenditure records of the master account. The login name of a member account will be displayed for the expenditure records of the member account.
  fee_records.[N].period_num
    number    Number of periods.
  total_count
    integer    Number of result sets. This parameter is returned only when the query is successful.
  currency
    string    Currency. USD
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": "USD",
  "fee_records": [
    {
      "adjustment_amount": null,
      "amount": 2063.12,
      "bill_date": "2020-12-21",
      "bill_type": 3,
      "bonus_amount": 0,
      "cash_amount": 2063.12,
      "charge_mode": "1",
      "cloud_service_type": "hws.service.type.ebs",
      "consume_time": "2024-11-06T16:00:00Z",
      "coupon_amount": 0,
      "credit_amount": 0,
      "customer_id": "8caf348df5fa4529aba5aea760608845",
      "debt_amount": 0,
      "discount_amount": 452.88,
      "effective_time": "2020-12-21T07:34:32Z",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_time": "2022-12-21T15:59:59Z",
      "flexipurchase_coupon_amount": 0,
      "formula": null,
      "free_resource_measure_id": null,
      "free_resource_usage": null,
      "measure_id": 1,
      "official_amount": 2516,
      "order_id": "CS2012211533IQJR1",
      "period_type": "19",
      "product_id": "90301-686007-0--0",
      "product_name": "",
      "product_spec_desc": "",
      "region": "ap-southeast-1",
      "region_name": "CN North-Beijng1",
      "relative_order_id": "ECS20200PU70955",
      "resource_id": null,
      "resource_name": null,
      "resource_tag": null,
      "resource_type": "hws.resource.type.volume",
      "ri_usage": null,
      "ri_usage_measure_id": null,
      "sku_code": "SAS",
      "spec_size": 300,
      "spec_size_measure_id": 17,
      "stored_card_amount": 0,
      "sub_resource_id": null,
      "sub_resource_name": null,
      "sub_resource_type_code": null,
      "sub_resource_type_name": null,
      "sub_service_type_code": null,
      "sub_service_type_name": null,
      "trade_id": "CS2012211533IQJR1",
      "trade_time": "2020-06-10T19:03:28Z",
      "unit": null,
      "unit_price": null,
      "usage": null,
      "usage_measure_id": null,
      "usage_type": null
    },
    {
      "adjustment_amount": null,
      "amount": 4,
      "bill_date": "2020-12-21",
      "bill_type": 1,
      "bonus_amount": 0,
      "cash_amount": 4,
      "charge_mode": "1",
      "cloud_service_type": "hws.service.type.ebs",
      "consume_time": "2024-11-06T16:00:00Z",
      "coupon_amount": 0,
      "credit_amount": 0,
      "customer_id": "8caf348df5fa4529aba5aea760608845",
      "debt_amount": 0,
      "discount_amount": 0,
      "effective_time": "2020-12-21T07:28:12Z",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_time": null,
      "flexipurchase_coupon_amount": 0,
      "formula": null,
      "free_resource_measure_id": null,
      "free_resource_usage": null,
      "measure_id": 1,
      "official_amount": 4,
      "order_id": "CS2012211528IP5Q1",
      "period_type": "19",
      "product_id": "90301-526111-0--0",
      "product_name": "EVS_SATA_5 years",
      "product_spec_desc": "EVS_SATA_LXH01100.0 GB",
      "region": "ap-southeast-1",
      "region_name": "CN North-Beijng1",
      "relative_order_id": null,
      "resource_id": null,
      "resource_name": null,
      "resource_tag": null,
      "resource_type": "hws.resource.type.volume",
      "ri_usage": null,
      "ri_usage_measure_id": null,
      "sku_code": "SATA_LXH01",
      "spec_size": 100,
      "spec_size_measure_id": 17,
      "stored_card_amount": 0,
      "sub_resource_id": null,
      "sub_resource_name": null,
      "sub_resource_type_code": null,
      "sub_resource_type_name": null,
      "sub_service_type_code": null,
      "sub_service_type_name": null,
      "trade_id": "CS2012211528IP5Q1",
      "trade_time": "2020-06-10T17:03:28Z",
      "unit": null,
      "unit_price": null,
      "usage": null,
      "usage_measure_id": null,
      "usage_type": null
    }
  ],
  "total_count": 40
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
