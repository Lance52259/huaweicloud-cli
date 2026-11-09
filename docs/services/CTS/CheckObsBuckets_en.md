# CheckObsBuckets

This API is used to check whether data can be transferred to the OBS bucket.

- Service: CTS (CTS)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/checkbucket`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID. For details, see Obtaining an Account ID and Project ID.
  --buckets.[N].bucket_location
    optional    string    body    OBS bucket location.
  --buckets.[N].bucket_name
    optional    string    body    OBS bucket name. The value contains 3 to 63 characters and must start with a digit or lowercase letter. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed.
  --buckets.[N].is_support_trace_files_encryption
    optional    boolean    body    Whether trace files are encrypted during transfer to an OBS bucket. This parameter must be used with kms_id.
  --buckets.[N].kms_id
    optional    string    body    Key ID used for encrypting transferred trace files. This parameter is mandatory when is_support_trace_files_encryption is set to true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CTS CheckObsBuckets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CTS CheckObsBuckets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "buckets": [
      {
        "bucket_location": "string",
        "bucket_name": "string",
        "is_support_trace_files_encryption": true,
        "kms_id": "string"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CTS CheckObsBuckets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  buckets.[N].bucket_name
    string    OBS bucket name. The value contains 3 to 63 characters and must start with a digit or lowercase letter. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed.
  buckets.[N].bucket_location
    string    OBS bucket location.
  buckets.[N].kms_id
    string    Key ID used for encrypting transferred trace files. This parameter is mandatory when is_support_trace_files_encryption is set to true.
  buckets.[N].is_support_trace_files_encryption
    boolean    Whether trace files are encrypted during transfer to an OBS bucket. This parameter must be used with kms_id.
  buckets.[N].check_bucket_response.error_code
    string    Error code.
  buckets.[N].check_bucket_response.error_message
    string    Error message.
  buckets.[N].check_bucket_response.response_code
    integer    Returned HTTP status code.
  buckets.[N].check_bucket_response.success
    boolean    Whether the transfer is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "buckets": [
    {
      "bucket_location": "cn-north-1",
      "bucket_name": "bucket1",
      "check_bucket_response": {
        "response_code": 200,
        "success": true
      },
      "is_support_trace_files_encryption": false,
      "kms_id": "1f26f8d8-65d4-436b-bea2-bd0ac1984f71"
    },
    {
      "bucket_location": "cn-north-2",
      "bucket_name": "bucket2",
      "check_bucket_response": {
        "error_code": "OBS.NoSuchBucket",
        "error_message": "Error message:Request Error.OBS servcie Error Message.",
        "response_code": 404,
        "success": false
      },
      "is_support_trace_files_encryption": false,
      "kms_id": "0c1b7d87-5186-411a-86ce-ed3b2ec848c9"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
