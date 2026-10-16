# AssociateKeypair

Binds an SSH key pair to a specified VM. (The private key of the SSH key pair for the VM is required if you want to replace the key pair, but not required if you want to reset the key pair.)

- Service: KPS (KPS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/keypairs/associate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keypair_name
    required    string    body    SSH key pair name
  --server.id
    required    string    body    ID of the VM that the SSH key pair is to be bound to (in order to replace or reset the original key pair).
  --server.auth.key
    optional    string    body    - If type is set to password, key indicates the password.
    - If type is set to keypair, key indicates the private key.
  --server.auth.type
    optional    string    body    This is an enumerated value. password or keypair.
  --server.disable_password
    optional    boolean    body    - true: SSH login is disabled on the VM.
             - false: SSH login is enabled on the VM.
  --server.port
    optional    integer    body    SSH listening port.
```

## Examples

1. Run `hcloud KPS AssociateKeypair --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KPS AssociateKeypair --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "keypair_name": "value",
    "server": {
      "auth": {
        "key": "value",
        "type": "value"
      },
      "disable_password": true,
      "id": "value",
      "port": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KPS AssociateKeypair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    ID returned when a task is successfully delivered.
  server_id
    string    Specifies the ID of the bound VM.
  status
    string    Task delivery status. The value of this parameter can be a success or a failure.
  error_code
    string    Error code returned when a task fails to be delivered.
  error_msg
    string    Error information returned when a task fails to be delivered.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "aee8d2fe-5484-4753-9177-5a38dc15546c"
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
