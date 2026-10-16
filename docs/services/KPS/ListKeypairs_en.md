# ListKeypairs

Querying the SSH Key Pair List

- Service: KPS (KPS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/keypairs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud KPS ListKeypairs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keypairs.[N].keypair.name
    string    SSH key pair name
  keypairs.[N].keypair.type
    string    Type of the SSH key pair. The value can be ssh or x509.
  keypairs.[N].keypair.scope
    string    Tenant-level or user-level. domain or user.
  keypairs.[N].keypair.public_key
    string    Public key information about an SSH key pair
  keypairs.[N].keypair.fingerprint
    string    Fingerprint information about an SSH key pair
  keypairs.[N].keypair.is_key_protection
    boolean    Whether to host keys
  keypairs.[N].keypair.frozen_state
    string    Frozen Status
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
  page_info.next_marker
    string    Query Address for Returning to the Next Page
  page_info.previous_marker
    string    Return to the query address of the previous page.
  page_info.current_count
    integer    Number of returned items.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keypairs": [
    {
      "keypair": {
        "fingerprint": "65:ca:87:0a:16:86:59:ea:57:ea:18:37:58:e2:04:b0",
        "frozen_state": 0,
        "is_key_protection": false,
        "name": "1hprr3TI",
        "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABjV8GvwpSs.....",
        "scope": "user",
        "type": "ssh"
      }
    }
  ],
  "page_info": {
    "current_count": 49,
    "next_marker": "KeyPair-dxxx",
    "previous_marker": "KeyPair-xxxx"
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
