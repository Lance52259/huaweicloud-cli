# StartTask

This API is used to start a migration task in paused or failed status.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/tasks/{{task_id}}/start`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    The migration task ID.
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
  --dst_security_token
    optional    string    body    The temporary token for accessing the destination node.
  --json_auth_file
    optional    string    body    Used for Google Cloud Storage authentication.
  --migrate_failed_object
    optional    boolean    body    Indicates whether to migrate all objects in the migration task. The default value is **false**, which indicates a full migration.
    If the value is **true**, only failed objects will be migrated again.
    If the value is **false** or not specified, all objects in the migration task will be migrated again.
  --source_cdn_authentication_key
    optional    string    body    The CDN authentication key.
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
  --src_security_token
    optional    string    body    The temporary token for accessing the source node.
  --src_sk
    optional    string    body    The SK for accessing the source node. Enter a maximum of 100 characters. This parameter is not required for URL list-based migration tasks.
```

## Examples

1. Run `hcloud OMS StartTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS StartTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "connection_string": "value",
    "dst_ak": "value",
    "dst_crypto_type": "value",
    "dst_kms_key_id": "value",
    "dst_security_token": "value",
    "dst_sk": "value",
    "json_auth_file": "value",
    "migrate_failed_object": true,
    "source_cdn_authentication_key": "value",
    "source_cdn_crypto_type": "value",
    "source_cdn_kms_key_id": "value",
    "src_ak": "value",
    "src_crypto_type": "value",
    "src_kms_key_id": "value",
    "src_security_token": "value",
    "src_sk": "value"
  },
  "path": {
    "project_id": "value",
    "task_id": 1
  }
}
```

```bash
hcloud OMS StartTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
