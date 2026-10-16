# EncryptCluster

This API is used to convert a cluster to an encrypted cluster. Constraint: The minimum version that supports cluster encryption is 8.0.0. The minimum guestAgent version that supports cluster encryption is 8.3.0.200.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/encrypt`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --encrypt.crypt_algorithm
    optional    string    body    Encryption type.
    - generalCipher: AES-CBC algorithm encryption.
    - SMcompatible: SM4 algorithm encryption.
  --encrypt.master_key_id
    optional    string    body    KMS key ID.
  --encrypt.master_key_name
    optional    string    body    KMS key name.
```

## Examples

1. Run `hcloud DWS EncryptCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS EncryptCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "encrypt": {
      "crypt_algorithm": "value",
      "master_key_id": "value",
      "master_key_name": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS EncryptCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  job_id
    string    Task ID, which can be used to query task progress information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c9080d08cc99d28018ccd139e942498"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
