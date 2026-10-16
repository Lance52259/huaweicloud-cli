# ExportPrivateKey

Export the private key of a specified key pair.

- Service: KPS (KPS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/keypairs/private-key/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keypair.name
    required    string    body    Specifies the name of the SSH key pair.
```

## Examples

```bash
hcloud KPS ExportPrivateKey --cli-profile=profileName --project_id=value --keypair.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keypair.name
    string    Indicates the name of the SSH key pair.
  keypair.private_key
    string    Private key of the SSH key pair
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keypair": {
    "name": "demo2",
    "private_key": "-----BEGIN RSA PRIVATE KEY-----..."
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
