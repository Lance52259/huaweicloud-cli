# ShowMigrationTask

This API is used to query migration task details.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/migration-task/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DCS ShowMigrationTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Migration task ID.
  task_name
    string    Migration task name.
  description
    string    Migration task description.
  status
    string    Migration task status. The value can be **SUCCESS**, **FAILED**, **MIGRATING**, or **TERMINATED**.
  migration_type
    string    Mode of the migration, which can be backup file import or online migration.
  migration_method
    string    Type of the migration, which can be full migration or incremental migration.
  ecs_tenant_private_ip
    string    -
  backup_files.file_source
    string    Data source, which can be an OBS bucket or a backup record.
  backup_files.bucket_name
    string    Name of the OBS bucket
  backup_files.files.[N].file_name
    string    Name of a backup file.
  backup_files.files.[N].size
    string    File size in bytes.
  backup_files.files.[N].update_at
    string    Time when the file was last modified. The format is YYYY-MM-DD HH:MM:SS.
  backup_files.backup_id
    string    Backup record ID. This parameter is mandatory when the data source is a backup record.
  network_type
    string    Network type. The value can be **vpc** or **vpn**.
  source_instance.addrs
    string    Source Redis name (specified in the **source_instance** parameter).
  source_instance.password
    string    Redis password. If a password is set, this parameter is mandatory.
  source_instance.task_status
    string    Indicates the task status.
  source_instance.id
    string    Specifies the Redis instance ID.
  source_instance.ip
    string    Redis IP address.
  source_instance.port
    string    Redis port number.
  source_instance.name
    string    Redis name.
  source_instance.proxy_multi_db
    boolean    Check whether multiple databases are enabled for the proxy instance.
  source_instance.db
    string    Redis database.
  target_instance.id
    string    Redis instance ID (mandatory in the **target_instance** parameter).
  target_instance.name
    string    Redis instance name (specified in the **target_instance** parameter).
  target_instance.password
    string    Redis password. If a password is set, this parameter is mandatory.
  target_instance.task_status
    string    migration task status
  target_instance.ip
    string    Redis IP address.
  target_instance.port
    string    Redis port number.
  target_instance.addrs
    string    Specifies the address of the Redis instance.
  target_instance.proxy_multi_db
    boolean    Check whether multiple databases are enabled for the proxy instance.
  target_instance.db
    string    Redis database.
  created_at
    string    Time when the migration task is created.
  updated_at
    string    Time when the migration task is complete.
  released_at
    string    Specifies the time when the migration server is released.
  version
    string    Version.
  resume_mode
    string    Operation mode, which can be auto or manual.
  supported_features.[N]
    array<string>    Supported features.
  tenant_vpc_id
    string    Specifies the VPC ID of a tenant.
  tenant_subnet_id
    string    Specifies the tenant subnet ID.
  tenant_security_group_id
    string    Specifies the tenant security group ID.
  bandwidth_limit_mb
    string    Indicates the bandwidth limit speed.
  task_status
    string    Indicates the task status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2019/10/22 14:44:30",
  "migrate_type": "incremental_migration",
  "network_type": "vpc",
  "source_instance": {
    "ip": "192.168.1.2:6379"
  },
  "status": "MIGRATING",
  "target_instance": {
    "id": "86157b69-8a62-47f9-8c55-fa6ddc8927ee",
    "name": "test-instance"
  },
  "task_id": "a276c1ffa0a54c2597fc824b917db317",
  "task_name": "migration1",
  "updated_at": "2019/10/22 18:00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
