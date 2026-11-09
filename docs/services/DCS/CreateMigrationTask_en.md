# CreateMigrationTask

This API is used to create a data migration task.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/migration-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --migration_method
    required    string    body    Type of the migration.
     The value can be:
     - **full_amount_migration**: full migration
     - **incremental_migration**: incremental migration
  --migration_type
    required    string    body    Mode of the migration.
     The value can be:
     - **backupfile_import**: importing backup files
     - **online_migration**: migrating data online
  --target_instance.id
    required    string    body    Redis instance ID (mandatory in the **target_instance** parameter).
  --task_name
    required    string    body    Migration task name.
  --backup_files.backup_id
    optional    string    body    Backup record ID. This parameter is mandatory when the data source is a backup record.
  --backup_files.bucket_name
    optional    string    body    Name of the OBS bucket
  --backup_files.file_source
    optional    string    body    Data source, which can be an OBS bucket or a backup record.
  --backup_files.files.[N].file_name
    optional    string    body    Name of a backup file.
  --backup_files.files.[N].size
    optional    string    body    File size in bytes.
  --backup_files.files.[N].update_at
    optional    string    body    Time when the file was last modified. The format is YYYY-MM-DD HH:MM:SS.
  --description
    optional    string    body    Migration task description.
  --network_type
    optional    string    body    Type of the network for communication between the source and target Redis when the migration mode is online data migration. The network type can VPC or VPN.
  --source_instance.addrs
    optional    string    body    Source Redis name (specified in the **source_instance** parameter).
  --source_instance.db
    optional    string    body    Redis database.
  --source_instance.id
    optional    string    body    Specifies the Redis instance ID.
  --source_instance.ip
    optional    string    body    Redis IP address.
  --source_instance.name
    optional    string    body    Redis name.
  --source_instance.password
    optional    string    body    Redis password. If a password is set, this parameter is mandatory.
  --source_instance.port
    optional    string    body    Redis port number.
  --source_instance.proxy_multi_db
    optional    boolean    body    Check whether multiple databases are enabled for the proxy instance.
  --source_instance.task_status
    optional    string    body    Indicates the task status.
  --target_instance.addrs
    optional    string    body    Specifies the address of the Redis instance.
  --target_instance.db
    optional    string    body    Redis database.
  --target_instance.ip
    optional    string    body    Redis IP address.
  --target_instance.name
    optional    string    body    Redis instance name (specified in the **target_instance** parameter).
  --target_instance.password
    optional    string    body    Redis password. If a password is set, this parameter is mandatory.
  --target_instance.port
    optional    string    body    Redis port number.
  --target_instance.proxy_multi_db
    optional    boolean    body    Check whether multiple databases are enabled for the proxy instance.
  --target_instance.task_status
    optional    string    body    migration task status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS CreateMigrationTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS CreateMigrationTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_files": {
      "backup_id": "string",
      "bucket_name": "string",
      "file_source": "self_build_obs",
      "files": [
        {
          "file_name": "string",
          "size": "string",
          "update_at": "string"
        }
      ]
    },
    "description": "create migration task",
    "migration_method": "full_amount_migration",
    "migration_type": "online_migration",
    "network_type": "vpc",
    "source_instance": {
      "addrs": "172.16.0.116:6379",
      "db": "string",
      "id": "string",
      "ip": "string",
      "name": "string",
      "password": "xxxxxx",
      "port": "string",
      "proxy_multi_db": true,
      "task_status": "string"
    },
    "target_instance": {
      "addrs": "string",
      "db": "string",
      "id": "4cd5dbb8-aacd-4603-b817-3e97d48c7a20",
      "ip": "string",
      "name": "dcs-cdrc",
      "password": "xxxxxx",
      "port": "string",
      "proxy_multi_db": true,
      "task_status": "string"
    },
    "task_name": "dcs-migration"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS CreateMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Migration task ID.
  name
    string    Migration task name.
  status
    string    Migration task status. The value can be **SUCCESS**, **FAILED**, **MIGRATING**, or **TERMINATED**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "8aa6999e71cb638b0171f485f5266ef0",
  "name": "dcs-test",
  "status": "MIGRATING"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
