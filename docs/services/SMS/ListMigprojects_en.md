# ListMigprojects

SMS enables you to use migration projects to manage source servers. This API is used to obtain the list of all migration projects under the current account.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/migprojects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    The number of migration projects recorded on each page
  --offset
    optional    integer    query    The offset.
```

## Examples

```bash
hcloud SMS ListMigprojects --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    The number of queried migration projects.
  migprojects.[N].id
    string    The migration project ID.
  migprojects.[N].name
    string    The migration project name.
  migprojects.[N].use_public_ip
    boolean    Indicates whether a public IP address is used for migration.
  migprojects.[N].isdefault
    boolean    Indicates whether the migration project is the default project.
  migprojects.[N].start_target_server
    boolean    Indicates whether the target server is started after the migration is complete.
  migprojects.[N].region
    string    The region name.
  migprojects.[N].speed_limit
    integer    The migration rate limit configured in the project. The unit is Mbit/s.
  migprojects.[N].exist_server
    boolean    Indicates whether there are servers in the migration project.
  migprojects.[N].description
    string    The migration project description.
  migprojects.[N].type
    string    The migration project type.
    **MIGRATE_BLOCK**
    **MIGRATE_FILE**
  migprojects.[N].enterprise_project
    string    The name of the enterprise project to which the migration project belongs.
  migprojects.[N].syncing
    boolean    Indicate whether continuous synchronization is performed after the full replication is complete.
  migprojects.[N].start_network_check
    boolean    Indicates whether network performance measurement is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 6,
  "migprojects": [
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": true,
      "name": "sms_test",
      "region": "06334e957c80d2642f39c0030856abdb",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "SystemProject",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "sms_test",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "sms_test_Test",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "sms_test002",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "sms_test003",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    }
  ]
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
