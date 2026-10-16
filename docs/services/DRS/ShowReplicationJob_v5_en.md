# ShowReplicationJob

This API is used to obtain detailed information of a specific backup migration task.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/backup-migration-jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
    **en-us**: English
    **zh-cn**: Chinese
  --job_id
    required    string    path    ID of a backup migration task.
```

## Examples

```bash
hcloud DRS ShowReplicationJob/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Task ID.
  status
    string    Task status. Values: **success** and **failed**
  create_time
    string    Time when a task is created.
  finish_time
    string    Time when a task is complete.
  backup_info.file_source
    string    Backup file source. The value can be **OBS** or **RDS**.
  backup_info.bucket_name
    string    The OBS bucket name.
  backup_info.file_info.[N].file_name
    string    The file name.
  backup_info.file_info.[N].file_size
    string    The size of a backup file.
  backup_info.file_info.[N].file_last_modify
    string    The last time when the backup file is modified.
  base_info.name
    string    Task name. The task name can be 4 to 50 characters in length. It is case-insensitive and can contain only letters, digits, hyphens (-), and underscores (_).
    	 - Minimum length: 4
    - Maximum length: 50
  base_info.engine_type
    string    DB engine.
    	 - sqlserver: RDS for SQL Server
  base_info.description
    string    Task description.
  base_info.tags.[N].key
    string    Tag key.
    The value can contain a maximum of 36 characters, including letters, digits, underscores (_), and hyphens (-).
  base_info.tags.[N].value
    string    The tag value. A tag value can contain letters, digits, spaces, and any of the following characters: _.:/=+-@
  base_info.enterprise_project_id
    string    Enterprise project ID.
  target_db_info.target_instance_id
    string    ID of the RDS for SQL Server instance to be restored for a backup migration task.
  target_db_info.ms_file_stream_status
    string    Whether FileStream is enabled for the destination instance. You can obtain the value from the API for querying RDS for SQL Server details.
  target_db_info.file_id
    string    ID of the RDS for SQL Server backup file. This parameter is mandatory when full RDS backup is used for restoration. You can obtain the value from the RDS backup management page.
  options.is_cover
    boolean    Whether to overwrite the destination database. The default value is **false**.
    	 **true**: indicates the destination database is overwritten.
    	 **false**: indicates the destination database is not overwritten.
  options.is_default_restore
    boolean    Whether to restore all databases by default.
    	 **true**: indicates all databases in the backup file are restored by default.
    	 **false**: indicates that you need to specify the name of the database to be restored in the **db_names** field.
  options.is_last_backup
    boolean    A complete restoration process involves restoring several incremental backup files. The destination DB instance will not be available until the last incremental backup file is restored. You can determine whether the selected backup file is the last one. Select **Yes** in either of the following scenarios:
    	 If you perform a one-time full migration only, set this parameter to **true**.
    	 If you perform an incremental migration and set the selected file as the last incremental backup file during a cutover migration, set this parameter to **false**.
  options.is_precheck
    boolean    Whether to perform pre-verification.
    true: Perform a pre-verification.
    false: Do not perform a per-verification.
  options.recovery_mode
    string    Restoration mode.
    	 **full**: indicates a full migration.
    	 **incre**: indicates an incremental migration.
  options.db_names.[N]
    array<string>    Database name.
  options.reset_db_name_map.{*}
    string    This field is a map. Currently, the format key is "", and **value** indicates the name of the new database.
    This function ignores the original database name in the backup file and restores the name of the new database by using DRS.
    Constraints:
    - The backup file contains only one database.
    - The backup file is a full backup file and restored at a time. Select **Full** for **Backup File Format** and **Yes** for **Last Backup Migration**.
  options.is_delete_backup_file
    boolean    Whether to delete the OBS backup file downloaded to the RDS for SQL Server disk when the backup file in the OBS bucket is used for restoration. By default, the backup file is deleted.
    - **true**: indicates that the backup file is deleted.
    - **false**: indicates that the backup file is not deleted.
  new_db_names
    string    New name of the mapped database for data backup and restoration.
  instance_name
    string    Name of the RDS DB instance.
  error_log
    string    Indicates causes of a failed migration task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_info": {
    "bucket_name": "zyy-obs",
    "file_info": [
      {
        "file_last_modify": "1706511360000",
        "file_name": "1706510914000_1_Test_Database.bak",
        "file_size": "704KB"
      }
    ],
    "file_source": "OBS"
  },
  "base_info": {
    "description": "Destination RDS instance name: rds-sqlserver2022-stand",
    "engine_type": "sqlserver",
    "enterprise_project_id": "0",
    "name": "DRS-6813"
  },
  "create_time": "2024-08-19T02:27:15Z",
  "finish_time": "2024-08-19T02:29:03Z",
  "id": "0667845a-6291-4e2a-95b0-190c0abjb703",
  "instance_name": "",
  "new_db_names": "[]",
  "options": {
    "db_names": [],
    "is_cover": true,
    "is_default_restore": true,
    "is_delete_backup_file": false,
    "is_last_backup": false,
    "is_precheck": true,
    "recovery_mode": "full"
  },
  "status": "SUCCESS",
  "target_db_info": {
    "target_instance_id": "0a3182607bc549bcb46cc9a8755761a6in04"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
