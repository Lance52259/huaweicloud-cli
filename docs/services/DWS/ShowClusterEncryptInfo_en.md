# ShowClusterEncryptInfo

This API is used to query cluster encryption information. This function is not supported for unencrypted clusters, and the returned information is empty. Constraint: The minimum version that supports cluster encryption is 8.0.0. The minimum guestAgent version that supports cluster encryption is 8.3.0.200.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/encrypt-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
```

## Examples

```bash
hcloud DWS ShowClusterEncryptInfo --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Encryption ID, used internally by DWS only.
  cluster_id
    string    Cluster ID.
  master_key_id
    string    KMS key ID.
  master_key_name
    string    KMS key name.
  last_rotate_key_time
    string    Last key rotation time.
  crypt_algorithm
    string    Encryption algorithm.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": "d4562cd3-4f49-4d06-93b4-ec338338cfce",
  "crypt_algorithm": "generalCipher",
  "id": "c6450cd3-4f49-4d06-93b4-ec338338cfce",
  "last_rotate_key_time": "2025-07-02T14:30:00",
  "master_key_id": "d92562ae-d635-4770-99d7-6cedbb1a2854",
  "master_key_name": "kms-01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
