# ListCustomerselfResourceRecordDetails

This API can be used to query usage details of each resource for a customer on the self-built platform. 


Postpaid customers who have enabled the monthly settlement can log in to Billing Center to query their resource usage details by referring to  [Resource Bill](https://support.huaweicloud.com/intl/en-us/usermanual-billing/bills_topic_100000063.html), and those who have not enabled the monthly settlement can follow the instructions described in  [Resource Bill](https://support.huaweicloud.com/intl/en-us/usermanual-billing/bills_topic_10000162.html)  to query their resource usage details.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/bills/customer-bills/res-records/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language.en_US: English.zh_CN: Chinese.The default value is zh_CN.
  --cycle
    required    string    body    Billing cycle of the queried resource usage details, which is in YYYY-MM format. Example: 2019-01  NOTE: Resource details generated before January 2019 are not supported.
  --bill_cycle_begin
    optional    string    body    The start time of a billing cycle. Format: YYYY-MM-DD.This parameter is mandatory when query_type is set to DAILY.
  --bill_cycle_end
    optional    string    body    The end time of a billing cycle. Format: YYYY-MM-DD.This parameter is mandatory when query_type is set to DAILY.
  --bill_type
    optional    integer    body    Bill type: 1: expenditure-purchase2: expenditure-renewal3: expenditure-change4: refund-unsubscription5: expenditure-use8: expenditure-auto-renewal9: adjustment-compensation14: expenditure-month-end deduction for support plan15: expenditure-tax16: adjustment-deduction17: expenditure-difference amount (min. guaranteed-actual) NOTE: Expenditure-difference amount (min. guaranteed-actual) determines the fees that a customer needs to pay if the customer does not reach the minimum expenditure limit stipulated in the signed contract. This rule is applicable to direct sales customers and referral customers who use postpaid method. 18: expenditure - monthly payment 20: refund-change23: savings plans used 24: refund-changing to Pay-Per-Use 100: refund-unsubscription tax101: adjustment-tax compensation102: adjustment-tax deduction
  --charge_mode
    optional    integer    body    Billing mode. The options are as follows: 1: Yearly/monthly3: Pay-per-use10: Reserved instances11: savings plan
  --cloud_service_type
    optional    string    body    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. 0: ID of a default project null: Non-project ID. Non-project indicates that enterprise project management is not available for this cloud service.
  --include_zero_record
    optional    boolean    body    Whether to return records for which the amount due is 0. true: Yesfalse: No
  --limit
    optional    integer    body    Page limit. The default value is 10.
  --method
    optional    string    body    Query method. oneself: Query the resource usage details of an enterprise itself.sub_customer: Query the resource usage details of enterprise's sub-customers.all: Query the resource usage details of an enterprise and its sub-customers. The default value is all. If this parameter is set to all and an enterprise has no sub-customers, the enterprise queries its own resource usage details.
  --offset
    optional    integer    body    Offset, which starts from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --payer_account_id
    optional    string    body    The account ID of the payer.If this parameter is not included or is set to null, it will not be used as a filter criterion. It cannot be set to "".
  --query_type
    optional    string    body    Type of information to be queried. The default value is BILLCYCLE.BILLCYCLE: By monthDAILY: By day
  --region
    optional    string    body    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  --res_instance_id
    optional    string    body    Resource instance ID.
  --resource_type
    optional    string    body    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types.
  --statistic_type
    optional    integer    body    Statistics type. The default value is 1. 1: By billing cycle2: By day3: By details
  --sub_customer_id
    optional    string    body    Enterprise member account ID.  NOTE: This parameter is invalid if method is not set to sub_customer.If method is set to sub_customer, this parameter must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListCustomerselfResourceRecordDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListCustomerselfResourceRecordDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bill_cycle_begin": "string",
    "bill_cycle_end": "string",
    "bill_type": 1,
    "charge_mode": 1,
    "cloud_service_type": "hws.service.type.ec2",
    "cycle": "2018-12",
    "enterprise_project_id": "6fbcf2f3-3164-4d32-9a3e-a8886dc38c24",
    "include_zero_record": "true",
    "limit": 10,
    "method": "string",
    "offset": 0,
    "payer_account_id": "string",
    "query_type": "string",
    "region": "ap-southeast-1",
    "res_instance_id": "76cac05dba2a4e92967f2eb85c3bea7f",
    "resource_type": "hws.resource.type.vm",
    "statistic_type": 1,
    "sub_customer_id": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListCustomerselfResourceRecordDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  monthly_records.[N].cycle
    string    Billing cycle of resource data, which is in YYYY-MM format. Example: 2020-01
  monthly_records.[N].bill_date
    string    Resource consumption date, which is in the format YYYY-MM-DD.  NOTE: This parameter has a value only when statistic_type is set to 2. Otherwise, null is returned.
  monthly_records.[N].bill_type
    integer    Bill type. 1: expenditure-purchase2: expenditure-renewal3: expenditure-change4: refund-unsubscription5: expenditure-use8: expenditure-auto-renewal9: adjustment-compensation14: expenditure-month-end deduction for support plan15: expenditure-tax16: adjustment-deduction17: expenditure-difference amount (min. guaranteed-actual) NOTE: Expenditure-difference amount (min. guaranteed-actual) determines the fees that a customer needs to pay if the customer does not reach the minimum expenditure limit stipulated in the signed contract. This rule is applicable to direct sales customers and referral customers who use postpaid method. 18: expenditure - monthly payment 20: refund-change100: refund-unsubscription tax 23: savings plans used 24: refund-changing to Pay-Per-Use101: adjustment-tax compensation102: adjustment-tax deduction
  monthly_records.[N].customer_id
    string    ID of the account that has consumption records. If a common account or enterprise member account is used to query consumption records, only the ID of the customer itself is displayed.If an enterprise master account is used to query consumption records, the consumption records of its own and its member accounts can be queried. The ID of a master or member account will be displayed.
  monthly_records.[N].region
    string    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  monthly_records.[N].region_name
    string    Name of a cloud service region, for example, CN North-Beijing1. Obtain the value from the Region column in Regions and Endpoints.
  monthly_records.[N].cloud_service_type
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  monthly_records.[N].resource_Type_code
    string    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types.
  monthly_records.[N].cloud_service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  monthly_records.[N].resource_type_name
    string    Resource type. For example, the resource type of ECS is Cloud Host.
  monthly_records.[N].res_instance_id
    string    Resource instance ID.
  monthly_records.[N].resource_name
    string    Resource name. When creating a resource, a customer can enter the resource name. Some resource names can also be changed during resource management.
  monthly_records.[N].resource_tag
    string    Resource tag. Customers can set tags when managing resources.
  monthly_records.[N].sku_code
    string    SKU code, which uniquely identifies the resource specification in a bill.
  monthly_records.[N].enterprise_project_id
    string    Enterprise project ID. 0: ID of a default project null: Non-project ID. Non-project indicates that enterprise project management is not available for this cloud service.
  monthly_records.[N].enterprise_project_name
    string    Enterprise project name.
  monthly_records.[N].charge_mode
    integer    Billing mode. The options are as follows: 1: Yearly/monthly3: Pay-per-use10: Reserved instances11: savings plan
  monthly_records.[N].consume_amount
    number    Consumption amount of a cloud service, including the amount of cash coupons and that of flexi-purchase coupons, accurate to eight decimal places.  NOTE: The value of consume_amount is equal to the sum of the values of cash_amount, credit_amount, coupon_amount, flexipurchase_coupon_amount, stored_card_amount, bonus_amount, debt_amount, and adjustment_amount.
  monthly_records.[N].cash_amount
    number    Amount paid in cash.
  monthly_records.[N].credit_amount
    number    Amount paid using the credit.
  monthly_records.[N].coupon_amount
    number    Amount paid using the cash coupon.
  monthly_records.[N].flexipurchase_coupon_amount
    number    Amount paid using the flexi-purchase coupon.
  monthly_records.[N].stored_card_amount
    number    Amount paid using the values-stored card.
  monthly_records.[N].bonus_amount
    number    Bonus payment amount (used for the bonus that is not cleared on the live network).
  monthly_records.[N].debt_amount
    number    Debt.
  monthly_records.[N].adjustment_amount
    number    Adjustment amount.
  monthly_records.[N].official_amount
    number    Standard price.
  monthly_records.[N].discount_amount
    number    Discount amount (based on the standard price).
  monthly_records.[N].measure_id
    integer    Unit. 1: Yuan/Dollar
  monthly_records.[N].period_type
    integer    Period type. The value can be: 19: Year20: Month24: Day25: Hour5: One-off
  monthly_records.[N].root_resource_id
    string    Root resource ID
  monthly_records.[N].parent_resource_id
    string    Parent resource ID
  monthly_records.[N].trade_id
    string    Order ID or transaction ID. If the value of bill_type is 1, 2, 3, 4, or 8, this field indicates the order ID. In other scenarios, it indicates the transaction ID (this parameter represents bills when fees are deducted at the end of a month. Otherwise, this parameter represents receivables.)
  monthly_records.[N].id
    string    Unique ID.This parameter is reserved.
  monthly_records.[N].product_spec_desc
    string    Product specification description.
  monthly_records.[N].sub_service_type_code
    string    This parameter is reserved.
  monthly_records.[N].sub_service_type_name
    string    This parameter is reserved.
  monthly_records.[N].sub_resource_type_code
    string    This parameter is reserved.
  monthly_records.[N].sub_resource_type_name
    string    This parameter is reserved.
  monthly_records.[N].sub_resource_id
    string    This parameter is reserved.
  monthly_records.[N].sub_resource_name
    string    This parameter is reserved.
  monthly_records.[N].pre_order_id
    string    Original order ID
  monthly_records.[N].az_code_infos.[N].az_code
    string    AZ code
  monthly_records.[N].payer_account_id
    string    The account ID of the payer.If the current account is an individual account, an account of an independent accounting member, or an enterprise master account, this parameter needs to be set to the ID of the current account.For a unified accounting member of an enterprise, this parameter can be set to the ID of the unified accounting member or the ID of their enterprise master.
  monthly_records.[N].effective_time
    string    Start time of using the resource corresponding to the fee.This field is valid when statistic_type is set to 3. This field is reserved when statistic_type is set to 1 or 2.
  monthly_records.[N].expire_time
    string    End time of using the resource corresponding to the fee.This field is valid when statistic_type is set to 3. This field is reserved when statistic_type is set to 1 or 2.
  monthly_records.[N].consume_time
    string    Expenditure time
  monthly_records.[N].be_id
    string    Huawei Cloud business entity ID.
  monthly_records.[N].extend_params.self_resource_id
    string    ID of the resource corresponding to the current fee.
  monthly_records.[N].extend_params.relation_infos.[N].relative_resource_id
    string    Associated resource ID.
  monthly_records.[N].extend_params.relation_infos.[N].relative_type
    string    Associated resource type.PARENT: parent resource ROOT: root resource
  monthly_records.[N].account_name
    string    Login name of a spending customer. If a common account or enterprise member account is used to query consumption records, only the login name of the customer itself is displayed. If an enterprise master account is used to query consumption records, the consumption records of its own and its member accounts can be queried. The login name of a master or member account will be displayed. The login name of the master account will be displayed for the expenditure records of the master account. The login name of a member account will be displayed for the expenditure records of the member account.
  monthly_records.[N].period_num
    number    Number of periods.
  monthly_records.[N].is_spot
    string    Whether the instance is a spot instance. Y: Yes N: No --: N/A (For example, this parameter is not involved for yearly/monthly or reserved instances and is displayed as --.) This parameter is valid when statistic_type is set to 3. This parameter is reserved when statistic_type is set to 1 or 2.
  monthly_records.[N].promotion_type
    string    Offer type. If no offer is included, null or an empty string is returned. If there are multiple types of offers, separate them using commas (,), for example, 300,500. This parameter is valid when statistic_type is set to 3. This parameter is reserved when statistic_type is set to 1 or 2.
  monthly_records.[N].payment_type
    string    Payment method. ALL_UPFRONT: all upfront PARTIAL_UPFRONT: partial upfront NO_UPFRONT: no upfront. This parameter is applicable to savings plans and reserved instances. This parameter is valid when statistic_type is set to 3. This parameter is reserved when statistic_type is set to 1 or 2.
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
  "monthly_records": [
    {
      "account_name": "be******7",
      "adjustment_amount": null,
      "az_code_infos": [
        {
          "az_code": "cn-north-1c"
        }
      ],
      "be_id": 0,
      "bill_date": "2020-03-01T00:00:00Z",
      "bill_type": 8,
      "bonus_amount": 0,
      "cash_amount": 0,
      "charge_mode": 10,
      "cloud_service_type": "hws.service.type.ec2",
      "cloud_service_type_name": "Elastic Cloud Server",
      "consume_amount": 4.46,
      "consume_time": "2024-11-06T16:00:00Z",
      "coupon_amount": 0,
      "credit_amount": 0,
      "customer_id": "8caf348df5fa4529aba5aea760608845",
      "cycle": "2020-03",
      "debt_amount": 4.46,
      "discount_amount": 0,
      "effective_time": "2024-07-06T16:00:00Z",
      "enterprise_project_id": "-1",
      "enterprise_project_name": "default",
      "expire_time": "2024-07-07T16:00:00Z",
      "extend_params": {
        "relation_infos": [
          {
            "relative_resource_id": "BO******1234",
            "relative_type": "ROOT"
          }
        ],
        "self_resource_id": "BO******1234"
      },
      "flexipurchase_coupon_amount": 0,
      "id": "037e8a2b******01-5f9eb5153cba_1",
      "is_spot": "N",
      "measure_id": 1,
      "official_amount": 4.46,
      "parent_resource_id": null,
      "payer_account_id": "053a******89b88480",
      "payment_type": "ALL_UPFRONT",
      "period_num": 2,
      "period_type": 20,
      "pre_order_id": "CS23******54B1AEW4J",
      "product_spec_desc": "High IO|200.0GB",
      "promotion_type": "300,500",
      "region": "ap-southeast-1",
      "region_name": "CN-Hong Kong",
      "res_instance_id": "01154-73310087-0",
      "resource_Type_code": "hws.resource.type.vm",
      "resource_name": null,
      "resource_tag": null,
      "resource_type_name": "Cloud Host",
      "root_resource_id": null,
      "sku_code": "5_sbgp",
      "stored_card_amount": 0,
      "sub_resource_id": null,
      "sub_resource_name": null,
      "sub_resource_type_code": null,
      "sub_resource_type_name": null,
      "sub_service_type_code": null,
      "sub_service_type_name": null,
      "trade_id": "CSYD******214V3CC02"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
