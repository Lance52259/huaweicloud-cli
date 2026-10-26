# ShowCustomerMonthlySum

This API can be used by customers to query their expenditure summaries on the self-built platform. The expenditure data is summarized by month.For details about how to log in to the Billing Center to query bill summary, see Viewing Summary Data in Bill Summary(https://support.huaweicloud.com/intl/en-us/usermanual-billing/bills-topic_0000108.html).

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/bills/customer-bills/monthly-sum`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --bill_cycle
    required    string    query    Billing cycle of the expenditure summary, which is in YYYY-MM format (GMT+08:00).
  --enterprise_project_id
    optional    string    query    Enterprise project ID.0: ID of a default project –1: The service does not support enterprise project management.For details about how to obtain an enterprise project ID, see How Do I Obtain an Enterprise Project ID(https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --limit
    optional    integer    query    Number of queried records each time. The default value is 10.
  --method
    optional    string    query    Query method.oneself: Query the expenditure data of the enterprise master account itself. sub_customer: Query the expenditure data of enterprise member accounts associated with the enterprise master account. all: Query the expenditure data of both the enterprise master account and its associated member accounts. The default value is all. If this parameter is set to all, and there are no member accounts associated, the expenditure data of the enterprise master account itself is queried.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0.
  --service_type_code
    optional    string    query    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  --sub_customer_id
    optional    string    query    ID of an enterprise member account. This parameter is invalid if method is not set to sub_customer. If method is set to sub_customer, this parameter must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ShowCustomerMonthlySum --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ShowCustomerMonthlySum --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "bill_cycle": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "method": "value",
    "offset": 1,
    "service_type_code": "value",
    "sub_customer_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ShowCustomerMonthlySum --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of the total records. The value must be greater than or equal to 0.
  bill_sums.[N].bill_cycle
    string    Billing cycle of the expenditure summary, which is in YYYY-MM format (GMT+08:00).
  bill_sums.[N].resource_type_code
    string    Resource type code. For example, the resource type code of ECS is hws.resource.type.vm.
  bill_sums.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs.
  bill_sums.[N].service_type_name
    string    Resource type. For example, the resource type of ECS is Cloud Host.
  bill_sums.[N].resource_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  bill_sums.[N].charging_mode
    integer    Billing mode. The options are as follows:1: yearly/monthly 3: pay-per-use 10: reserved instances 11: savings plan
  bill_sums.[N].official_amount
    number    List price.
  bill_sums.[N].official_discount_amount
    number    Discounted amount.
  bill_sums.[N].truncated_amount
    number    Truncated amount.
  bill_sums.[N].consume_amount
    number    Amount. Amount = List price – Discounted amount – Truncated amount
  bill_sums.[N].coupon_amount
    number    Cash coupon amount.
  bill_sums.[N].flexipurchase_coupon_amount
    number    Flexi-purchase coupon amount. This parameter is reserved.
  bill_sums.[N].stored_value_card_amount
    number    Stored-value card amount. This parameter is reserved.
  bill_sums.[N].debt_amount
    number    Arrears. Amount that a customer owes when the customer's account balance is insufficient for fee deduction.
  bill_sums.[N].writeoff_amount
    number    Write-off amount.
  bill_sums.[N].cash_amount
    number    Balance in the cash account.
  bill_sums.[N].credit_amount
    number    Balance in the credit account.
  bill_sums.[N].measure_id
    integer    Unit. 1: Yuan/Dollar
  bill_sums.[N].bill_type
    integer    Bill type.1: expenditure 2: refund 3: adjustment
  bill_sums.[N].customer_id
    string    Account ID of the customer who has expenditure records. If a common account or enterprise member account is used to query expenditure records, only the expenditure records of the customer itself can be queried, and the ID of the customer itself is displayed here. If an enterprise master account is used to query expenditure records, the expenditure records of its own and its member accounts can be queried. The ID of a master or member account that has expenditures will be displayed. The ID of the master account will be displayed for the expenditure records of the master account. The ID of a member account will be displayed for the expenditure records of the member account.
  bill_sums.[N].account_name
    string    Login name of a spending customer. If a common account or enterprise member account is used to query consumption records, only the login name of the customer itself is displayed. If an enterprise master account is used to query consumption records, the consumption records of its own and its member accounts can be queried. The login name of a master or member account will be displayed. The login name of the master account will be displayed for the expenditure records of the master account. The login name of a member account will be displayed for the expenditure records of the member account.
  consume_amount
    number    Total amount (including unsubscriptions).
  debt_amount
    number    Arrears in total.
  coupon_amount
    number    Cash coupon amount.
  flexipurchase_coupon_amount
    number    Flexi-purchase coupon amount. This parameter is reserved.
  stored_value_card_amount
    number    Stored-value card amount. This parameter is reserved.
  cash_amount
    number    Balance in the cash account.
  credit_amount
    number    Balance in the credit account.
  writeoff_amount
    number    Write-off amount.
  measure_id
    integer    Unit. 1: Yuan/Dollar
  currency
    string    Currency. USD
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bill_sums": [
    {
      "bill_cycle": "2020-07",
      "bill_type": 1,
      "cash_amount": 0,
      "charging_mode": 3,
      "consume_amount": 7,
      "coupon_amount": 0,
      "credit_amount": 7,
      "customer_id": "05b5fef62300d2ad0f98c00befba72c0",
      "debt_amount": 0,
      "flexipurchase_coupon_amount": 0,
      "measure_id": 1,
      "official_amount": 7,
      "official_discount_amount": 0,
      "resource_type_code": "hws.resource.type.bandwidth",
      "resource_type_name": "bandwidth package",
      "service_type_code": "hws.service.type.vpc",
      "service_type_name": "Virtual Private Cloud",
      "stored_value_card_amount": 0,
      "truncated_amount": 2.363856,
      "writeoff_amount": 0
    },
    {
      "bill_cycle": "2020-07",
      "bill_type": 1,
      "cash_amount": 0,
      "charging_mode": 3,
      "consume_amount": 2280,
      "coupon_amount": 0,
      "credit_amount": 2280,
      "customer_id": "05b5fef62300d2ad0f98c00befba72c0",
      "debt_amount": 0,
      "flexipurchase_coupon_amount": 0,
      "measure_id": 1,
      "official_amount": 3524.424,
      "official_discount_amount": 0,
      "resource_type_code": "hws.resource.type.kms",
      "resource_type_name": "Customer Master Key",
      "service_type_code": "hws.service.type.kms",
      "service_type_name": "Data Encryption Workshop",
      "stored_value_card_amount": 0,
      "truncated_amount": 1244.424,
      "writeoff_amount": 0
    }
  ],
  "cash_amount": 1306,
  "consume_amount": 16964,
  "coupon_amount": 464,
  "credit_amount": 15194,
  "currency": "USD",
  "debt_amount": 0,
  "flexipurchase_coupon_amount": 0,
  "measure_id": 1,
  "stored_value_card_amount": 0,
  "total_count": 2,
  "writeoff_amount": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
