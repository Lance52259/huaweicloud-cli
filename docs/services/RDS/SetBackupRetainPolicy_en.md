# SetBackupRetainPolicy

Setting Backup Retention Policy

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/backup-retain-policy`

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
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    - en-us
    - zh-cn
    
    **Default value**：
    
    en-us.
  --auto
    required    string    body    **Description**
    
    Automatic backup retention policy. NONE indicates no backup is retained, LAST indicates only the latest backup is retained, and ALL indicates all backups are retained.
    
    **Constraints**
    
    N/A
    
    **Value range**
    
    NONE, LAST, ALL
    
    **Default value**
    
    N/A
  --instanceids.[N]
    required    array<string>    body    **Description**
    
    Instance ID list. The instance ID is the unique identifier of an instance.
    
    **Constraints**
    
    N/A
    
    **Value range**
    
    Instance ID can only contain letters and digits, with a length of 36 characters.
    
    **Default value**
    
    N/A
  --manual
    required    string    body    **Description**
    
    Manual backup retention policy. NONE indicates no backup is retained, LAST indicates only the latest backup is retained, and ALL indicates all backups are retained.
    
    **Constraints**
    
    N/A
    
    **Value range**
    
    NONE, LAST, ALL
    
    **Default value**
    
    N/A
```

## Examples

1. Run `hcloud RDS SetBackupRetainPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetBackupRetainPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auto": "value",
    "instanceids": [
      {}
    ],
    "manual": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SetBackupRetainPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"{\"successful\"}"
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
