# StartSyncTask

This API is used to start a paused a synchronization task. Currently, this API is only available CN North-Beijing4, CN East-Shanghai1 and CN Southwest-Guiyang1.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/sync-tasks/{{sync_task_id}}/start`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sync_task_id
    required    string    path    The synchronization task ID.
  --dst_ak
    required    string    body    The AK for accessing the destination node. Enter a maximum of 100 characters.
  --dst_sk
    required    string    body    The SK for accessing the destination node. Enter a maximum of 100 characters.
  --src_ak
    required    string    body    The AK for accessing the source node. Enter a maximum of 100 characters. This parameter is not required for URL list-based migration tasks.
  --src_sk
    required    string    body    The SK for accessing the source node. Enter a maximum of 100 characters. This parameter is not required for URL list-based migration tasks.
  --dst_crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --dst_kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --source_cdn_authentication_key
    optional    string    body    The CDN authentication key.
  --source_cdn_crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --source_cdn_kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --src_crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --src_kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
```

## Examples

1. Run `hcloud OMS StartSyncTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS StartSyncTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dst_ak": "value",
    "dst_crypto_type": "value",
    "dst_kms_key_id": "value",
    "dst_sk": "value",
    "source_cdn_authentication_key": "value",
    "source_cdn_crypto_type": "value",
    "source_cdn_kms_key_id": "value",
    "src_ak": "value",
    "src_crypto_type": "value",
    "src_kms_key_id": "value",
    "src_sk": "value"
  },
  "path": {
    "project_id": "value",
    "sync_task_id": "value"
  }
}
```

```bash
hcloud OMS StartSyncTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
