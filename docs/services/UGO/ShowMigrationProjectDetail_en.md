# ShowMigrationProjectDetail

This API is used to query migration project details. It can be called only when the value of migration_project_status is READY.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/migration-projects/{{migration_project_id}}/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --migration_project_id
    required    string    path    Migration project ID.
```

## Examples

```bash
hcloud UGO ShowMigrationProjectDetail --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  migration_project_id
    integer    Migration project ID.
  migration_project_name
    string    Migration project status.
  evaluation_project_name
    string    Evaluation project name.
  source_db_info.port
    string    Port.
  source_db_info.ip
    string    IP address.
  source_db_info.user_name
    string    Username.
  source_db_info.service_name
    string    Service name.
  source_db_info.connection_string
    string    Connection string.
  target_db_info.port
    string    Port.
  target_db_info.ip
    string    IP address.
  target_db_info.user_name
    string    Username.
  target_db_info.service_name
    string    Service name.
  target_db_info.connection_string
    string    Connection string.
  created_time
    string    Creation time.
  updated_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "2022-06-20T04:11:13Z",
  "evaluation_project_name": "ugo_best",
  "migration_project_id": 220,
  "migration_project_name": "ugo_migration_2",
  "source_db_info": {
    "connection_string": "100.xx.xxx.xxx:1521:ORCL",
    "ip": "",
    "port": "",
    "service_name": "",
    "user_name": "ugo"
  },
  "target_db_info": {
    "connection_string": "",
    "ip": "19x.1x8.x.96",
    "port": "3306",
    "service_name": "ugo",
    "user_name": "root"
  },
  "updated_time": "2022-06-20T04:11:13Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
