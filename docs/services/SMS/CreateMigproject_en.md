# CreateMigproject

This API is used to create a migration project.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/migprojects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    The migration project name.
  --region
    required    string    body    The region name.
  --type
    required    string    body    The migration project type.
    **MIGRATE_BLOCK**
    **MIGRATE_FILE**
  --description
    optional    string    body    The migration project description.
  --enterprise_project
    optional    string    body    The enterprise project name.
  --exist_server
    optional    boolean    body    Specifies whether an existing server is as the target server.
  --isdefault
    optional    boolean    body    Indicates whether the migration project is the default project.
  --speed_limit
    optional    integer    body    The migration rate limit, in Mbit/s. **0** indicates no limit.
  --start_network_check
    optional    boolean    body    Indicates whether network performance measurement is enabled.
  --start_target_server
    optional    boolean    body    Indicates whether the target server is started after the migration is complete.
  --syncing
    optional    boolean    body    Indicates whether continuous synchronization is performed after the first replication or synchronization is complete.
  --use_public_ip
    optional    boolean    body    Indicates whether a public IP address is used for migration.
```

## Examples

1. Run `hcloud SMS CreateMigproject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS CreateMigproject --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "enterprise_project": "value",
    "exist_server": true,
    "isdefault": true,
    "name": "value",
    "region": "value",
    "speed_limit": 1,
    "start_network_check": true,
    "start_target_server": true,
    "syncing": true,
    "type": "value",
    "use_public_ip": true
  }
}
```

```bash
hcloud SMS CreateMigproject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The ID of the newly added migration project.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
