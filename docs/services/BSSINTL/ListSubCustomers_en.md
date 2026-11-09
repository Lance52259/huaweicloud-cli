# ListSubCustomers

This API is used to query your customers.

Visit  [Querying Customers](https://support.huaweicloud.com/intl/en-us/usermanual-bpconsole/en-us_topic_0072435115.html)  to learn about how to query customers in Partner Center.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/sub-customers/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --account_name
    optional    string    body    Account name. If the customer has created an IAM user, enter the account name of the master account. For details about the two concepts, see "Account" and "IAM User" in Basic Concepts. Fuzzy search is supported.
  --associated_on_begin
    optional    string    body    Start time of the association time range (UTC time). Value format: YYYY-MM-DD'T'hh:mm:ss'Z', for example, 2019-05-06T08:05:01Z.
  --associated_on_end
    optional    string    body    End time of the association time range (UTC time). Value format: YYYY-MM-DD'T'hh:mm:ss'Z', for example, 2019-05-06T08:05:01Z.
  --association_type
    optional    string    body    Association type. 1: indicates Referral.3: indicates Reseller.
  --customer
    optional    string    body    Name used by customer for real-name authentication, which can be queried using fuzzy search.
  --customer_id
    optional    string    body    Customer account ID. You can call the API for Querying Customers to obtain the value of this parameter, or you can obtain the value of the domain ID from the response of the API for Creating a Customer.If this parameter is not included in the request parameters, is set to "", or is set to null, it cannot be used as a filter criterion.
  --indirect_partner_id
    optional    string    body    Reseller ID. For details about how to obtain the ID, see Querying the List of Huawei Cloud Resellers. This parameter is mandatory for querying the list of customers of a Huawei Cloud reseller.
  --label
    optional    string    body    Tag. Fuzzy search is supported.
  --limit
    optional    integer    body    Number of customers queried each time. The default value is 10.
  --offset
    optional    integer    body    Offset, which starts from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListSubCustomers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListSubCustomers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account_name": "xxxxx",
    "associated_on_begin": "2019-05-06T08:05:01Z",
    "associated_on_end": "2019-05-06T08:05:01Z",
    "association_type": "2",
    "customer": "Cindy",
    "customer_id": "4ar9fjg8ugfxxxxxxxx",
    "indirect_partner_id": "si3fjg8ugfxxxxxxxx",
    "label": "xxxx",
    "limit": "10",
    "offset": "0"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  customer_infos.[N].customer
    string    Name that has passed the real-name authentication.
  customer_infos.[N].account_name
    string    Account name. If the customer has created an IAM user, the account name of the master account is returned.
  customer_infos.[N].customer_id
    string    Customer account ID.
  customer_infos.[N].associated_on
    string    Time when a customer is associated with a partner. The value is UTC time in "yyyy-MM-dd 'T' HH:mm:ss 'Z'" format, such as 2019-05-06T08:05:01Z. HH ranges from 0 to 23, and mm and ss ranges from 0 to 59.
  customer_infos.[N].association_type
    string    Association type. 1: indicates Referral.3: indicates Reseller.
  customer_infos.[N].label
    string    Tag.
  customer_infos.[N].telephone
    string    Customer phone number.
  customer_infos.[N].verified_status
    string    Real-name authentication status. -1: The real name is not authenticated.0: Real-name authentication is under review.1: The real-name authentication is not passed.2: The real name is authenticated.3: Real-name authentication failed.
  customer_infos.[N].country_code
    string    Country code, which is the country code prefix of a phone number. Example: 0086 for China
  customer_infos.[N].customer_type
    integer    Customer type. -1: None0: Individual1: Enterprise When a customer is registered, customerType is -1. The customer can set customerType in the account center or select the enterprise or individual real-name authentication to determine the customer type.
  customer_infos.[N].is_frozen
    integer    Whether to freeze the account. 0: No1: Yes
  customer_infos.[N].account_managers.[N].account_name
    string    Name of the account manager.
  customer_infos.[N].xaccount_id
    string    Unique user ID on the partner sales platform. The ID is allocated by the partner.
  customer_infos.[N].xaccount_type
    string    Platform ID assigned by Huawei to a partner. This value is assigned by Huawei. For details about how to obtain the platform ID, see How Do I Obtain the xaccountType Value?
  customer_infos.[N].customer_level
    string    Customer tier. V0V1V2V3V4V5
  customer_infos.[N].email
    string    Customer's email address.
  count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": "1",
  "customer_infos": [
    {
      "account_managers": [
        {
          "account_name": "tan_ma"
        }
      ],
      "account_name": "betahc_kehu107",
      "associated_on": "2021-01-05T06:35:51Z",
      "association_type": "1",
      "country_code": "0086",
      "customer": "sun***01",
      "customer_id": "0b11fa********870f20c003f6a53940",
      "customer_level": "V0",
      "customer_type": 0,
      "email": "test***@123",
      "is_frozen": "0",
      "label": "sunny",
      "telephone": "134****6666",
      "verified_status": "2",
      "xaccount_id": "98**9707",
      "xaccount_type": "***_IDP"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
