# StartTaskGroup

This API is used to resume a paused migration task group by ID.

- Service: OMS (OMS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/taskgroups/{{group_id}}/start`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    The task group ID.
  --dst_ak
    required    string    body    The AK of the destination node. Enter a maximum of 100 characters.
  --dst_sk
    required    string    body    The SK of the destination node. Enter a maximum of 100 characters.
  --connection_string
    optional    string    body    Connection string for Microsoft Cloud Blob authentication.
  --dst_crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --dst_kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --json_auth_file
    optional    string    body    Used for Google Cloud Storage authentication.
  --source_cdn_authentication_key
    optional    string    body    cdn authentication key
  --source_cdn_crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --source_cdn_kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --src_ak
    optional    string    body    The AK for accessing the source node. Enter a maximum of 100 characters. This parameter is not required for URL list-based migration tasks.
  --src_crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --src_kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --src_sk
    optional    string    body    The SK for accessing the source node. Enter a maximum of 100 characters. This parameter is not required for URL list-based migration tasks.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OMS StartTaskGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS StartTaskGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "connection_string": "string",
    "dst_ak": "dst_ak",
    "dst_crypto_type": "DEFAULT",
    "dst_kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "dst_sk": "dst_sk",
    "json_auth_file": "string",
    "source_cdn_authentication_key": "AtqPaHv2cBxxxxxxx...",
    "source_cdn_crypto_type": "DEFAULT",
    "source_cdn_kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "src_ak": "src_ak",
    "src_crypto_type": "DEFAULT",
    "src_kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "src_sk": "src_sk"
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OMS StartTaskGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
