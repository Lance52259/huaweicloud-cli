# CreateInstance

Create an enterprise repository instance

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charge_mode
    required    string    body    Instance billing mode. Currently supports postPaid (pay-as-you-go).
  --enterprise_project_id
    required    string    body    Enterprise project ID
  --name
    required    string    body    Name of the enterprise repository instance. Must be 3 to 48 characters long, start with a lowercase letter, and cannot end with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed, and hyphens cannot be consecutive.
  --project_id
    required    string    body    Project ID where the VPC and subnet are located
  --spec
    required    string    body    Specification of the enterprise repository instance. Currently supports Basic (swr.ee.basic) and Professional (swr.ee.professional).
  --subnet_id
    required    string    body    User's subnet network ID
  --vpc_id
    required    string    body    User's Virtual Private Cloud (VPC) ID
  --description
    optional    string    body    Description of the enterprise repository instance
  --enable_intranet_access
    optional    boolean    body    Whether to create internal network access. If this value is not passed, internal network access will be created by default.
  --encrypt_type
    optional    string    body    OBS bucket encryption type. Empty value uses AES-256 encryption. 'gm' uses national cipher encryption.
  --obs_bucket_name
    optional    string    body    Custom OBS bucket name. If specified, obs_encrypt and encrypt_type are not required.
  --obs_enc_kms_key_id
    optional    string    body    Key ID of KMS, which is used to encrypt the automatically created OBS bucket. The encryption algorithm can be AES-256 or SM4. If this parameter is specified, OBS bucket encryption must be enabled and you cannot specify a custom OBS bucket.
  --obs_encrypt
    optional    boolean    body    Whether OBS bucket encryption is enabled. If enabled, the encryption algorithm can be specified using encrypt_type.
  --resource_tags.[N].key
    optional    string    body    Tag key
  --resource_tags.[N].value
    optional    string    body    Tag value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charge_mode": "postPaid",
    "description": "string",
    "enable_intranet_access": true,
    "encrypt_type": "gm",
    "enterprise_project_id": "string",
    "name": "string",
    "obs_bucket_name": "string",
    "obs_enc_kms_key_id": "string",
    "obs_encrypt": true,
    "project_id": "string",
    "resource_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "spec": "swr.ee.basic",
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID
  instance_id
    string    Instance ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "instance_id": "c6bc8d38-e14d-4767-a5c1-d55db63a2fb4",
  "job_id": "d8d691c4-27c4-4199-8c47-19dea40e5631"
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
