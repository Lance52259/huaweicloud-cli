# SetRdsDBFaultPolicy

Set kernel fault handling policy.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/failover/db-policy`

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
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --db_policy
    required    string    body    **Description**：
    
    Kernel fault handling policy.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - repairFirst: repair first
    - failoverFirst: failover first
    
    **Default**：
    
    None.
```

## Examples

```bash
hcloud RDS SetRdsDBFaultPolicy --cli-profile=profileName --project_id=value --instance_id=value --db_policy=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  errmsg
    string    **Description**：
    
    Error message.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  state
    string    **Description**：
    
    Request status.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errmsg": "string",
  "state": "string"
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
