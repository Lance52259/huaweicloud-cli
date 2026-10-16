# ShowMigproject

This API is used to query details about a migration project with a specified ID.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/migprojects/{{mig_project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --mig_project_id
    required    string    path    The migration project ID.
```

## Examples

```bash
hcloud SMS ShowMigproject --cli-profile=profileName --mig_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Migration project name. The value can contain only letters, digits, underscores (_), and hyphens (-).
  description
    string    The migration project description.
  isdefault
    boolean    Indicates whether the migration project is the default project.
  region
    string    The region name.
  start_target_server
    boolean    Indicates whether the target server is started after the migration is complete.
  speed_limit
    integer    The migration rate limit, in Mbit/s.
  use_public_ip
    boolean    Indicates whether a public IP address is used for migration.
  exist_server
    boolean    Specifies whether an existing server is as the target server.
  type
    string    The migration project type.
    **MIGRATE_BLOCK**
    **MIGRATE_FILE**
  enterprise_project
    string    The enterprise project name.
  syncing
    boolean    Indicates whether continuous synchronization is performed after the first replication or synchronization is complete.
  start_network_check
    boolean    Indicates whether network performance measurement is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "isdefault": true,
  "name": "456",
  "region": null,
  "speed_limit": 0,
  "start_target_server": false,
  "use_public_ip": true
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
