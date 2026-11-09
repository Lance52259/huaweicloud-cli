# CreatePersonalRealnameAuth

This API can be used to submit an individual real-name authentication application.


An individual customer can refer to the instructions described in  [Overall Process](https://support.huaweicloud.com/intl/en-us/usermanual-account/en-us_topic_0119621532.html)  to complete the real-name authentication.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/customers/realname-auths/individual`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --customer_id
    required    string    body    Customer account ID. You can call the API in Querying Customers to obtain the customer ID.
  --identify_type
    required    integer    body    Authentication method. 0: Using the individual certificate
  --name
    required    string    body    Name.
  --verified_file_url.[N]
    required    array<string>    body    Attachment URL for individual certificate authentication. The URL must be entered in sequence.Assume that the name of the picture for the passport profile page is abc023 and that for the customer holding the passport profile page is def004. abc023 def004 Enter the URL in the preceding sequence. The file name is case sensitive. Currently, certificate attachments must be in .jpg, .jpeg, .bmp, .png, .gif, or .pdf format. The maximum size of a single file is 10 MB.The URL is a relative URL and does not need to contain the bucket name or download directory. It only needs to contain the subdirectory and corresponding file name in the download directory. Example:If the uploaded attachments are stored in the following location of the bucket, enter abc023.jpg:https://bucketname.obs.Endpoint.myhuaweicloud.com/download/abc023.jpg If the uploaded attachments are stored in the following location of the bucket, enter test/abc023.jpg:https://bucketname.obs.Endpoint.myhuaweicloud.com/download/test/abc023.jpg
  --verified_number
    required    string    body    Certificate number.
  --xaccount_type
    required    string    body    Platform ID assigned by Huawei to a partner. This value is assigned by Huawei. For details about how to obtain the platform ID, see How Do I Obtain the xaccountType Value?
  --change_type
    optional    integer    body    Change type. -1: First time real-name authentication
  --verified_type
    optional    integer    body    Certificate type. 3: Passport. Two attachments need to be uploaded: the picture of the profile page, and the picture of the customer holding the passport in hands (the profile page on the front side). 5: Exit-Entry Permit for Traveling to and from Hong Kong and Macao. Three attachments need to be uploaded: the picture of the front side of Exit-Entry Permit (profile page), the picture of the back side of Exit-Entry Permit, and the picture of the customer holding Exit-Entry Permit in hands (profile page on the front side). 6: Mainland Travel Permit for Taiwan Residents. Three attachments need to be uploaded: the picture of the front side of Mainland Travel Permit (profile page), the picture of the back side of Mainland Travel Permit, and the picture of the customer holding Mainland Travel Permit in hands (profile page on the front side). 9: Residence Permit for Hong Kong and Macao Residents. Three attachments need to be uploaded: the picture of the profile side of Residence Permit for Hong Kong and Macao Residents, the picture of the national emblem side of Residence Permit for Hong Kong and Macao Residents, and the picture of the customer holding Residence Permit for Hong Kong and Macao Residents in hands (profile side on the front side). 10: Residence Permit for Taiwan Residents. Three attachments need to be uploaded: the picture of the profile side of Residence Permit for Taiwan Residents, the picture of the national emblem side of Residence Permit for Taiwan Residents, and the picture of the customer holding Residence Permit for Taiwan Residents in hands (profile side on the front side). This parameter needs to be specified only when identify_type is set to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL CreatePersonalRealnameAuth --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL CreatePersonalRealnameAuth --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "change_type": "-1",
    "customer_id": "06a7969058802f0c0f01c00b91846780",
    "identify_type": "0",
    "name": "Cindy",
    "verified_file_url": [
      {}
    ],
    "verified_number": "XXXXXXXXXXXXXX",
    "verified_type": "0",
    "xaccount_type": "XXXXXX_IDP"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL CreatePersonalRealnameAuth --cli-profile=profileName --cli-jsonInput=request.json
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
