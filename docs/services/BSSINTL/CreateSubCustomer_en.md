# CreateSubCustomer

This API is used to create a HUAWEI CLOUD account for a customer when the customer creates an account on your sales platform, and bind the customer account on the partner sales platform to the HUAWEI CLOUD account. In addition, the HUAWEI CLOUD account is bound to the partner account.


>![](public_sys-resources/icon-caution.gif) **CAUTION:** 

>-   After a HUAWEI CLOUD account is created for a customer, SAML authentication is required if the customer wants to switch from the partner sales platform to the HUAWEI CLOUD official website. For details, see "SAML Authentication" in  [Web UI Mode](https://support.huaweicloud.com/intl/en-us/api-bpconsole/jac_00001.html).

>-   If you do not enter the email address when creating a customer, the customer cannot receive any email notification from HUAWEI CLOUD. The customer needs to log in to the HUAWEI CLOUD to add the email address by itself.

>-   When the API for creating a customer is invoked, HUAWEI CLOUD will synchronously create a HUAWEI CLOUD customer account and send the customer ID and account name to the partner platform. Then, HUAWEI CLOUD associates the customer with the partner asynchronously. To query the association result, you can invoke the API described in  [Querying Customers](https://support.huaweicloud.com/intl/en-us/api-bpconsole/mc_00021.html).

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/sub-customers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_area
    required    string    body    Two-letter ID representing the country/region of the customer. The ID complies with the ISO 3166 standard. Example: MX for Mexico
  --xaccount_id
    required    string    body    Unique user ID on the partner sales platform. The ID is allocated by the partner.
  --xaccount_type
    required    string    body    Platform ID assigned by Huawei to a partner. This value is assigned by Huawei. For details about how to obtain the platform ID, see How Do I Obtain the xaccountType Value?
  --domain_name
    optional    string    body    HUAWEI CLOUD username of the customer. If this parameter is left blank, the value is generated randomly. The value cannot start with op_ or shadow_ and cannot contain only digits. The verification length is 5 to 32 digits and the verification rules are ^\(\[a-zA-Z_-\]\(\[a-zA-Z0-9_-\]\)\*\)$.
  --email
    optional    string    body    Email address. Format: The value must contain @.
  --include_association_result
    optional    boolean    body    Whether to return the result of associating a partner and sub-customer. true: Returns the association result.false: Does not return the association result. The default value is false.
  --indirect_partner_id
    optional    string    body    Reseller ID. For details about how to obtain such IDs, see Querying the List of Huawei Cloud Resellers. This parameter is mandatory for creating a customer for a Huawei Cloud reseller.
  --is_close_market_ms
    optional    string    body    Whether to disable the marketing message sending function. true: Disable this function.false: Retain this function enabled (default).
  --password
    optional    string    body    The password must meet the following rules: Contains at least two of the following character types: uppercase letters, lowercase letters, digits, and special characters.Differs from the account name or the account name in reverse order.Does not contain the email address. If this parameter is left blank, a user does not have a password and cannot directly log in to HUAWEI CLOUD. In this case, the user can only switch to HUAWEI CLOUD from the partner system using SSO.
  --verification_code
    optional    string    body    Verification code. Invoke the API described in Sending a Verification Code to obtain the verification code. If no email address is available, you do not need to enter the verification code.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL CreateSubCustomer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL CreateSubCustomer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_area": "HK",
    "domain_name": "test",
    "email": "xxx@huawei.com",
    "include_association_result": true,
    "indirect_partner_id": "a0d736359ada40aab6502d1a828c1809",
    "is_close_market_ms": "true",
    "password": "xxxxxxx",
    "verification_code": "253xxx",
    "xaccount_id": "35reyxxxx",
    "xaccount_type": "xxx_IDP"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL CreateSubCustomer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain_id
    string    Customer ID. This parameter is returned only when the operation is successful or an error whose code is CBC.99000050 occurs.
  domain_name
    string    HUAWEI CLOUD username of the customer. If the request contains this parameter, the response must contain the same parameter value as the request.If the request does not contain this parameter, the response contains a 32-bit character string randomly generated by the system. This parameter is returned only when the operation is successful or an error whose code is CBC.99000050 occurs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "06a7969058802f0c0f01c00b91846780",
  "domain_name": "a0d736359ada40aab6502d1a828c1809"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
