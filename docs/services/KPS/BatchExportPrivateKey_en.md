# BatchExportPrivateKey

Exporting private keys of key pairs in batches. A maximum of 10 records can be exported at a time.

- Service: KPS (KPS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/keypairs/private-key/batch-export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N].keypair.fingerprint
    optional    string    body    Fingerprint information about an SSH key pair
  --[N].keypair.frozen_state
    optional    string    body    Frozen Status
             - 0: normal, not frozen
             - 1: frozen due to common causes
             - 2: frozen by the public security bureau
             - 3: frozen due to common causes and by the public security bureau
             - 4: frozen due to violations
             - 5: frozen due to common causes and violations
             - 6: frozen by the public security bureau and due to violations
             - 7: frozen by the public security bureau and due to common causes and violations
             - 8: frozen due to lack of real-name authentication
             - 9: frozen due to common causes and lack of real-name authentication
             - 10: frozen by the public security bureau and due to lack of real-name authentication
  --[N].keypair.is_key_protection
    optional    boolean    body    Whether to host keys
  --[N].keypair.name
    optional    string    body    SSH key pair name
  --[N].keypair.public_key
    optional    string    body    Public key information about an SSH key pair
  --[N].keypair.scope
    optional    string    body    Tenant-level or user-level. domain or user.
  --[N].keypair.type
    optional    string    body    Type of the SSH key pair. The value can be ssh or x509.
```

## Examples

1. Run `hcloud KPS BatchExportPrivateKey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KPS BatchExportPrivateKey --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "keypair": {
      "fingerprint": "value",
      "frozen_state": "value",
      "is_key_protection": true,
      "name": "value",
      "public_key": "value",
      "scope": "value",
      "type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KPS BatchExportPrivateKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"keypairs.zip"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
