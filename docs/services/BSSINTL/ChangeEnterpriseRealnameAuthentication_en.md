# ChangeEnterpriseRealnameAuthentication

This API can be used to submit a real-name authentication change application.


For details about how to change an individual account to an enterprise account through real-name authentication, visit  [Changing an Individual Account to an Enterprise Account](https://support.huaweicloud.com/intl/en-us/usermanual-account/en-us_topic_0119621543.html).

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `PUT /v2/customers/realname-auths/enterprise`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --change_type
    required    integer    body    Change type. 1: Change individual real-name authentication to enterprise real-name authentication.
  --corp_name
    required    string    body    Organization name. The value cannot contain only digits, special characters, or spaces.
  --customer_id
    required    string    body    Customer account ID. You can call the API in Querying Customers to obtain the customer ID.
  --identify_type
    required    integer    body    Authentication method. 1: Using the enterprise's certificate scanned copy
  --verified_file_url.[N]
    required    array<string>    body    URL of the certificate attachment file used for enterprise certificate authentication. The attachment URL must be entered in sequence. Enter the name of the attachment of the enterprise certificate first. If the enterprise personal information exists, enter the name of the ID card attachment of the enterprise personal information. The order of the enterprise certificate attachments is as follows: First: Picture of the front side of the enterprise certificate Second: Picture of the back side of the enterprise certificate The order of the individual certificate attachments is as follows: First: Picture of the front side of the personal ID card (profile side) Second: Picture of the back side of the personal ID card (national emblem side) If the enterprise does not have a legal entity, and its first attachment is the picture of the front side of the enterprise certificate abc.023, and the second attachment is the back side of the enterprise certificate def004, then upload the attachments in the following sequence: abc023 def004 Enter the URL in the preceding sequence. The file name is case sensitive. Currently, certificate attachments can only be in .jpg, .jpeg, .bmp, .png, .gif, or .pdf format. The maximum size of a single file is 10 MB. The URL is a relative URL and does not need to contain the bucket name or download directory. It only needs to contain the subdirectory and corresponding file name in the download directory. Example: If the uploaded attachments are stored in the following location of the bucket, enter abc023.jpg: https://bucketname.obs.Endpoint.myhuaweicloud.com/download/abc023.jpg If the uploaded attachments are stored in the following location of the bucket, enter test/abc023.jpg: https://bucketname.obs.Endpoint.myhuaweicloud.com/download/test/abc023.jpg
  --verified_number
    required    string    body    Enterprise certificate number.
  --xaccount_type
    required    string    body    Platform ID assigned by Huawei to a partner. This value is assigned by Huawei. For details about how to obtain the platform ID, see How Do I Obtain the xaccountType Value?
  --certificate_type
    optional    integer    body    Enterprise certificate type. 0: Enterprise's business license1: Legal entity certificate2: Legal entity registration certificate3: Administrative law enforcement subject certificate4: Organization code certificate99: Others
  --enterprise_person.certifier_role
    optional    string    body    Legal entity role. legalPerson: Legal representative
  --enterprise_person.legel_id_number
    optional    string    body    Legal entity card ID.
  --enterprise_person.legel_name
    optional    string    body    Legal entity name.
  --reg_address
    optional    string    body    Enterprise registration address for real-name authentication.
  --reg_country
    optional    string    body    Registration country entered for real-name authentication. Enter the two-letter code that stands for the country. For example, enter CN for China.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ChangeEnterpriseRealnameAuthentication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ChangeEnterpriseRealnameAuthentication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "certificate_type": 1,
    "change_type": 1,
    "corp_name": "value",
    "customer_id": "value",
    "enterprise_person": {
      "certifier_role": "value",
      "legel_id_number": "value",
      "legel_name": "value"
    },
    "identify_type": 1,
    "reg_address": "value",
    "reg_country": "value",
    "verified_file_url": [
      {}
    ],
    "verified_number": "value",
    "xaccount_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ChangeEnterpriseRealnameAuthentication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_review
    integer    Whether to transfer to manual review. This parameter is returned only when the status code is 200. 0: No1: Yes
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_review": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
