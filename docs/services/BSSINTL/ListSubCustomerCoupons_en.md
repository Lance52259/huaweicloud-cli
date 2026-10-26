# ListSubCustomerCoupons

Partners can query information about their coupons.


Partners can following the instructions described in  [Viewing Cash Coupons](https://support.huaweicloud.com/intl/en-us/usermanual-bpconsole/dp_060502.html)  to view the issued cash coupons in Partner Center, and view details about a cash coupon.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>HUAWEI CLOUD \(International site\) does not provide flexi-purchase coupons or discount coupons.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/promotions/benefits/coupons`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --active_end_time
    optional    string    query    End time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  --active_start_time
    optional    string    query    Activation time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  --coupon_id
    optional    string    query    Coupon ID.
  --coupon_type
    optional    integer    query    Coupon type. 1: Cash coupon 2: Discount coupon (reserved) 3: Product coupon (reserved) 4: Flexi-purchase coupon (reserved)
  --limit
    optional    integer    query    Number of coupons queried each time. The default value is 10.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --order_id
    optional    string    query    Order ID.
  --promotion_plan_id
    optional    string    query    Promotion plan ID.
  --source_id
    optional    string    query    Coupon source. If the coupon is sent by a partner, the parameter value is the partner ID. To query coupons issued by a partner, enter the partner ID.
  --status
    optional    integer    query    Customer coupon status. 1: Inactivated 2: To be used 3: Used 4: Expired 5: Withdrawn
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListSubCustomerCoupons --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListSubCustomerCoupons --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "active_end_time": "value",
    "active_start_time": "value",
    "coupon_id": "value",
    "coupon_type": 1,
    "limit": 1,
    "offset": 1,
    "order_id": "value",
    "promotion_plan_id": "value",
    "source_id": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListSubCustomerCoupons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of records that meet the search criteria.
  user_coupons.[N].coupon_id
    string    Coupon ID.
  user_coupons.[N].coupon_code
    string    Coupon code.
  user_coupons.[N].status
    integer    Coupon status 1: Inactivated2: To be used3: Used4: Expired5: Withdrawn
  user_coupons.[N].customer_id
    string    Customer account ID.
  user_coupons.[N].coupon_type
    integer    Coupon type. 1: Cash coupon2: Discount coupon (reserved)3: Product coupon (reserved)4: Flexi-purchase coupon (reserved)
  user_coupons.[N].measure_id
    integer    Measurement unit. 1: Dollar
  user_coupons.[N].face_value
    number    Coupon amount.
  user_coupons.[N].valid_time
    string    Effective time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z
  user_coupons.[N].expire_time
    string    Expiration time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z
  user_coupons.[N].order_id
    string    Order ID.
  user_coupons.[N].promotion_plan_id
    string    Promotion plan ID.
  user_coupons.[N].plan_name
    string    Promotion plan name.
  user_coupons.[N].plan_desc
    string    Promotion plan description.
  user_coupons.[N].media_type
    integer    Medium type. 1: E-coupon2: Paper coupon
  user_coupons.[N].fetch_method
    integer    Obtaining method. 1: Claimed online2: Redeemed online 3: Issued online 4: Obtained offline 5: Rewarded based on events
  user_coupons.[N].use_limits.[N].use_limiti_info_id
    string    Usage limit ID.
  user_coupons.[N].use_limits.[N].limit_key
    string    Usage limit. For details about the value, see Table 4.
  user_coupons.[N].use_limits.[N].value1
    string    Value 1.
  user_coupons.[N].use_limits.[N].value2
    string    Value 2.
  user_coupons.[N].use_limits.[N].value_unit
    string    Value unit.
  user_coupons.[N].use_limits.[N].limit_type
    string    Limit type.
  user_coupons.[N].use_limits.[N].promotion_plan_id
    string    Promotion plan ID.
  user_coupons.[N].active_time
    string    Activation time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z
  user_coupons.[N].reserve_time
    string    Usage time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z
  user_coupons.[N].promotion_id
    string    Promotion ID.
  user_coupons.[N].create_time
    string    Creation time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z
  user_coupons.[N].coupon_version
    integer    Coupon version. 1: Old version. Coupons of the old version can be used only once.2: New version. Coupons of the new version can be used repeatedly.
  user_coupons.[N].balance
    number    Coupon balance. Unit: USD For coupons of the old version, this parameter is left empty.
  user_coupons.[N].lock_order_id
    string    ID of the order for the coupon. For coupons of the old version, this parameter is left empty.
  user_coupons.[N].coupon_usage
    string    Coupon usage.
  user_coupons.[N].is_frozen
    string    Whether a coupon is frozen. 0: No1: Yes
  user_coupons.[N].currency
    string    Currency. The options are as follows: USD
  user_coupons.[N].extend_param1
    string    Extended field.
  user_coupons.[N].source_id
    string    Coupon source. If the coupon is sent by a partner, the parameter value is the partner ID.If the coupon is issued for an activity, the parameter value is the activity ID.Coupons redeemed by cloud beans: Cloud bean IDCoupons issued as rewards of accumulated consumption: Consumption accumulation reward IDCoupons issued as rewards for lucky draw: Lucky draw IDCoupons issued based on events: Event IDCustomized coupons: Creator ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "user_coupons": [
    {
      "active_time": "2019-09-16T16:00:00Z",
      "balance": "100",
      "coupon_code": "CP19092406014086E3",
      "coupon_id": "CP19092406014086E3",
      "coupon_type": "1",
      "coupon_usage": "170719190603338056FEH60VIRWEP",
      "coupon_version": "2",
      "create_time": "2019-09-16T16:00:00Z",
      "currency": "USD",
      "customer_id": "c9e731c4663646988ef4cdb3122837b6",
      "expire_time": "2019-09-16T16:00:00Z",
      "extend_param1": "2019091702368200",
      "face_value": "100",
      "fetch_method": "1",
      "is_frozen": "0",
      "lock_order_id": "CS1904011928GIBHC",
      "measure_id": "1",
      "media_type": "1",
      "order_id": "CS1904011928GIBHC",
      "plan_desc": "532USDCoupon desc",
      "plan_name": "532USDCoupon name",
      "promotion_id": "promotionPlanId5322584",
      "promotion_plan_id": "promotionPlanId5322584",
      "reserve_time": "2019-09-16T16:00:00Z",
      "source_id": "c9e731c4663646988ef4cdb3122837b6",
      "status": "2",
      "use_limits": [
        {
          "limit_key": "simultaneousUseWithDiscountCoupon",
          "limit_type": "=",
          "promotion_plan_id": "promotionPlanId5322584",
          "use_limiti_info_id": "CP19092406014086E3",
          "value1": "1",
          "value2": "",
          "value_unit": ""
        }
      ],
      "valid_time": "2019-09-16T16:00:00Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
