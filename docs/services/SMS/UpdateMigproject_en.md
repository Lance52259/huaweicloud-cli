# UpdateMigproject

This API is used to modify a migration project.

- Service: SMS (SMS)
- API Version: v3
- Request: `PUT /v3/migprojects/{{mig_project_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --mig_project_id
    required    string    path    The migration project ID.
  --description
    optional    string    body    The migration project description.
  --enterprise_project
    optional    string    body    The enterprise project name.
  --exist_server
    optional    boolean    body    Specifies whether an existing server is as the target server.
  --isdefault
    optional    boolean    body    Indicates whether the migration project is the default project.
  --name
    optional    string    body    Migration project name. The value can contain only letters, digits, underscores (_), and hyphens (-).
  --region
    optional    string    body    The region name.
  --speed_limit
    optional    integer    body    The migration rate limit, in Mbit/s.
  --start_network_check
    optional    boolean    body    Indicates whether network performance measurement is enabled.
  --start_target_server
    optional    boolean    body    Indicates whether the target server is started after the migration is complete.
  --syncing
    optional    boolean    body    Indicates whether continuous synchronization is performed after the first replication or synchronization is complete.
  --type
    optional    string    body    The migration project type.
    **MIGRATE_BLOCK**
    **MIGRATE_FILE**
  --use_public_ip
    optional    boolean    body    Indicates whether a public IP address is used for migration.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UpdateMigproject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateMigproject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "enterprise_project": "string",
    "exist_server": true,
    "isdefault": true,
    "name": "string",
    "region": "string",
    "speed_limit": 0,
    "start_network_check": true,
    "start_target_server": true,
    "syncing": true,
    "type": "MIGRATE_BLOCK",
    "use_public_ip": true
  },
  "path": {
    "mig_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UpdateMigproject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    The default migration project was modified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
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
