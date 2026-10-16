# ListKeypairDetail

Querying SSH Key Pair Details

- Service: KPS (KPS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/keypairs/{{keypair_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keypair_name
    required    string    path    Key pair name.
```

## Examples

```bash
hcloud KPS ListKeypairDetail --cli-profile=profileName --project_id=value --keypair_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keypair.name
    string    SSH key pair name
  keypair.id
    integer    SSH key pair ID
  keypair.type
    string    SSH key pair type. ssh or x509.
  keypair.scope
    string    Tenant-level or user-level. domain or user.
  keypair.public_key
    string    Public key information about an SSH key pair
  keypair.fingerprint
    string    Fingerprint information about an SSH key pair
  keypair.is_key_protection
    boolean    Whether to host keys
  keypair.deleted
    boolean    Tag that indicates an SSH key pair is deleted
  keypair.description
    string    Description of an SSH key pair
  keypair.user_id
    string    User that an SSH key pair belongs to
  keypair.create_time
    integer    Time when the SSH key pair was created. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  keypair.delete_time
    integer    Time when the SSH key pair was deleted. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  keypair.update_time
    integer    Time when the SSH key pair was updated. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  keypair.frozen_state
    integer    Frozen Status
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
  keypair.key_id
    string    Key ID。
  keypair.algorithm
    string    Generation algorithm。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keypair": {
    "create_time": 1581507580000,
    "delete_time": null,
    "deleted": false,
    "description": "12345",
    "fingerprint": "65:ca:87:0a:16:86:59:ea:57:ea:18:37:58:e2:04:b0",
    "frozen_state": 0,
    "id": 116248,
    "is_key_protection": false,
    "name": "1hprr3TI",
    "public_key": "ssh-rsa AAAGenerated-by-Nova",
    "scope": "user",
    "type": "ssh",
    "update_time": null,
    "user_id": "6c2a33b1b8474d0dbac0a24297127525"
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
