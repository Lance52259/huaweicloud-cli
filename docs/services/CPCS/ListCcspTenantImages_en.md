# ListCcspTenantImages

This API is used to query the image of cryptographic service.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_name
    optional    string    query    Image name.
  --limit
    optional    integer    query    Number of returned records. The default value is **10**.
  --offset
    optional    integer    query    Index position. The query starts from the next data record specified by **offset**. The default value is **0**.
  --service_type
    optional    string    query    Type of service to which the image belongs.
    - **ENCRYPT_DECRYPT**: encryption and decryption service
    - **SIGN_VERIFY**: signature and verification service
    - **KMS**: Key Management Service (KMS)
    - **TIMESTAMP**: timestamp service
    - **COLLA_SIGN**: collaborative signature service
    - **OTP**: one-time password (OTP) service
    - **DB_ENCRYPT**: database encryption service
    - **FILE_ENCRYPT**: file encryption service
    - **TIMESTAMP**: timestamp service
    - **DIGIT_SEAL**: digital signature service
    - **SSL_VPN**: SSL VPN service
  --sort_dir
    optional    string    query    Sorting direction, which can be:
    - **DESC**: descending order (default)
    - **ASC**: ascending order
  --sort_key
    optional    string    query    Sorting attribute, which can be:
    - **create_time**: Time when the image was created (default)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ListCcspTenantImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ListCcspTenantImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "image_name": "value",
    "limit": 1,
    "offset": 1,
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ListCcspTenantImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of images that meet the conditions.
  result.[N].image_id
    string    Image ID.
  result.[N].image_name
    string    Image name.
  result.[N].service_type
    string    Service to which the image belongs.
  result.[N].arch_type
    string    System architecture of the image:
    - **X86_64**: x86
    - **ARRCH**: Arm
  result.[N].specification_id
    string    Specification ID.
  result.[N].create_time
    string    Image import time, which is a UNIX timestamp, in ms.
  result.[N].version_type
    string    Version type.
  result.[N].trust_domain
    string    Domain whitelist. Use commas (,) to separate multiple domains.
  result.[N].vendor_name
    string    Vendor name.
  result.[N].vendor_image_version
    string    Vendor version.
  result.[N].ccsp_version_need
    string    Version of the (vendor) platform on which the cryptographic service depends.
  result.[N].hw_image_version
    string    Huawei version
  result.[N].description
    string    Description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "arch_type": "X86_64",
      "create_time": "1702181694618",
      "image_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "image_name": "test",
      "service_type": "SIGN_VERIFY",
      "specification_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfbcd"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
