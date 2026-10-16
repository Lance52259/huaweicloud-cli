# ModifyNewBackupEncrypt

Set backup encryption switch

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/encryption`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    
    **Default**：
    
    en-us.
  --instance_id
    required    string    path    **Description**：
    
    Instance ID, which is the unique identifier of an instance.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --enabled
    required    boolean    body    **Description**：
    
    Whether to enable backup encryption.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - true: Enable backup encryption
    - false: Disable backup encryption
    
    **Default**：
    
    None.
  --kms_key
    optional    string    body    **Description**：
    
    KMS key ID, used for backup encryption.
    
    **Limitations**：
    
    Required when enabled is true, not required when enabled is false.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
```

## Examples

1. Run `hcloud RDS ModifyNewBackupEncrypt --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ModifyNewBackupEncrypt --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enabled": true,
    "kms_key": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ModifyNewBackupEncrypt --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
