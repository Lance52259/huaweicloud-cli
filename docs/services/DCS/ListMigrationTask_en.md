# ListMigrationTask

This API is used to query the migration task list.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/migration-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed per page.
  --name
    optional    string    query    Migration task name.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud DCS ListMigrationTask --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of migration tasks.
  migration_tasks.[N].task_id
    string    Migration task ID.
  migration_tasks.[N].task_name
    string    Migration task name.
  migration_tasks.[N].status
    string    Migration task status. The value can be **SUCCESS**, **FAILED**, **MIGRATING**, or **TERMINATED**.
  migration_tasks.[N].migration_type
    string    Mode of the migration, which can be backup file import or online migration.
  migration_tasks.[N].migration_method
    string    Type of the migration, which can be full migration or incremental migration.
  migration_tasks.[N].ecs_tenant_private_ip
    string    -
  migration_tasks.[N].data_source
    string    Source Redis address, which is **ip:port** or a bucket name.
  migration_tasks.[N].source_instance_name
    string    Name of the source instance. If the source Redis is self-hosted, this parameter is left blank.
  migration_tasks.[N].source_instance_id
    string    ID of the source instance. If the source Redis is self-hosted, this parameter is left blank.
  migration_tasks.[N].target_instance_addrs
    string    Target Redis address. The format is **ip:port**.
  migration_tasks.[N].target_instance_name
    string    Target instance name.
  migration_tasks.[N].target_instance_id
    string    Target instance ID.
  migration_tasks.[N].created_at
    string    Time when the migration task is created.
  migration_tasks.[N].description
    string    Description of a migration task.
  migration_tasks.[N].source_instance_status
    string    Status of the source instance. If a self-built Redis instance is used, this parameter is left blank.
  migration_tasks.[N].target_instance_status
    string    Status of the target instance.
  migration_tasks.[N].source_instance_subnet_id
    string    Specifies the subnet ID of the source instance. If the Redis is created, leave this parameter blank.
  migration_tasks.[N].target_instance_subnet_id
    string    Specifies the subnet ID of the target instance.
  migration_tasks.[N].source_instance_spec_code
    string    Specifies the source instance specification code. If a self-built Redis is used, leave this parameter blank.
  migration_tasks.[N].target_instance_spec_code
    string    Specifies the ID of the target instance flavor.
  migration_tasks.[N].error_message
    string    Error information.
  migration_tasks.[N].released_at
    string    Specifies the time when the migration server is released.
  migration_tasks.[N].version
    string    Version.
  migration_tasks.[N].resume_mode
    string    Operation mode, which can be auto or manual.
  migration_tasks.[N].supported_features.[N]
    array<string>    Supported features.
  target_instance_address
    string    Target instance address
  migration_method
    string    Migration methods include full migration and incremental migration.
  task_name
    string    Migration task name.
  target_instance_id
    string    Target instance ID.
  source_instance_name
    string    The name of the source instance. It is blank if the self built Redis.
  target_instance_name
    string    Target instance name
  migrate_type
    string    Migration task types include backup file import and online migration.
  created_at
    string    Migration task creation time.
  source_instance_id
    string    The source instance ID, which is empty if the self built Redis.
  task_id
    string    Migration task ID.
  data_source
    string    Source Redis address, in the format of ip: port or bucket name.
  status
    string    Migration task status. The values of this field include SUCCESS, FAILED, MIGRATING, TERMINATED.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2021-06-16T06:12:55.508Z",
  "data_source": "192.168.0.200:6379",
  "migrate_type": "online_migration",
  "migration_method": "incremental_migration",
  "source_instance_id": "132e0017-715b-4556-930a-95c7db7e8f7a",
  "source_instance_name": "migration-resource",
  "status": "TERMINATED",
  "target_instance_addrs": "192.168.0.153:6379",
  "target_instance_id": "eb1a8d1c-9ea6-4fcd-ac43-c3d3c2493f06",
  "target_instance_name": "migration-target",
  "task_id": "2944a563-6f27-4604-9c16-a9a53cd95cc7",
  "task_name": "dcs-migration-test-6-16"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
