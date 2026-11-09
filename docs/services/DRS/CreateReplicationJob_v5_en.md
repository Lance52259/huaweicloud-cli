# CreateReplicationJob

This API is used to configure backup migration tasks in three common scenarios.
Backup migration supports the following common scenarios:
- Full migration of backup files in OBS buckets
- Full+incremental migration of backup files in OBS buckets
- Full migration of the RDS full backup

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/backup-migration-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --backup_info.file_source
    required    string    body    The backup file source. Letters in the value must be in upper case.
    -	 OBS: The backup file source is backup files stored in self-built Object Storage Service (OBS) buckets.
    -	 RDS: The backup file source is the backups of an RDS DB instance.
  --backup_info.files.[N].name
    required    string    body    Backup file name.
  --base_info.engine_type
    required    string    body    DB engine.
    	 - sqlserver: RDS for SQL Server
  --base_info.name
    required    string    body    Task name. The task name can be 4 to 50 characters in length. It is case-insensitive and can contain only letters, digits, hyphens (-), and underscores (_).
    	 - Minimum length: 4
    - Maximum length: 50
  --options.is_last_backup
    required    boolean    body    A complete restoration process involves restoring several incremental backup files. The destination DB instance will not be available until the last incremental backup file is restored. You can determine whether the selected backup file is the last one. Select **Yes** in either of the following scenarios:
    	 If you perform a one-time full migration only, set this parameter to **true**.
    	 If you perform an incremental migration and set the selected file as the last incremental backup file during a cutover migration, set this parameter to **false**.
  --options.is_precheck
    required    boolean    body    Whether to perform pre-verification.
    true: Perform a pre-verification.
    false: Do not perform a per-verification.
  --options.recovery_mode
    required    string    body    Restoration mode.
    	 **full**: indicates a full migration.
    	 **incre**: indicates an incremental migration.
  --target_db_info.target_instance_id
    required    string    body    ID of the RDS for SQL Server instance to be restored for a backup migration task.
  --backup_info.bucket_name
    optional    string    body    The OBS bucket name. This parameter is mandatory when the backup file in an OBS bucket is used for data restoration.
    The value can be 3 to 63 characters in length and can contain only lowercase letters, digits, hyphens (-), and periods (.). It must start and end with a letter or digit, and cannot be an IP address.
    If you choose to obtain a backup file from an OBS bucket, this parameter is mandatory. You can log in to OBS Browser client by referring to [Logging In to OBS Browser](https://support.huaweicloud.com/intl/en-us/clientogw-obs/en-us_topic_0045853477.html). On the home page, you can obtain the name of the bucket where the backup file is located from the OBS bucket list.
  --backup_info.files.[N].obs_path
    optional    string    body    File path in the OBS bucket.
    	 Mandatory in OBS scenarios.
    	 Default configuration in RDS scenarios.
  --backup_info.files.[N].rds_source_instance_id
    optional    string    body    Instance to which the backup file belongs.
    	 Default configuration in OBS scenarios.
    	 Mandatory in RDS scenarios.
  --backup_info.files.[N].rds_version
    optional    string    body    Database version of the backup file.
    	 Default configuration in OBS scenarios.
    	 Mandatory in RDS scenarios.
  --base_info.description
    optional    string    body    Task description.
  --base_info.enterprise_project_id
    optional    string    body    Enterprise project ID.
  --base_info.tags.[N].key
    optional    string    body    Tag key.
    The value can contain a maximum of 36 characters, including letters, digits, underscores (_), and hyphens (-).
  --base_info.tags.[N].value
    optional    string    body    The tag value. A tag value can contain letters, digits, spaces, and any of the following characters: _.:/=+-@
  --options.db_names.[N]
    optional    array<string>    body    Database name.
  --options.is_cover
    optional    boolean    body    Whether to overwrite the destination database. The default value is **false**.
    	 **true**: indicates the destination database is overwritten.
    	 **false**: indicates the destination database is not overwritten.
  --options.is_default_restore
    optional    boolean    body    Whether to restore all databases by default.
    	 **true**: indicates all databases in the backup file are restored by default.
    	 **false**: indicates that you need to specify the name of the database to be restored in the **db_names** field.
  --options.is_delete_backup_file
    optional    boolean    body    Whether to delete the OBS backup file downloaded to the RDS for SQL Server disk when the backup file in the OBS bucket is used for restoration. By default, the backup file is deleted.
    - **true**: indicates that the backup file is deleted.
    - **false**: indicates that the backup file is not deleted.
  --options.reset_db_name_map.{*}
    optional    string    body    This field is a map. Currently, the format key is "", and **value** indicates the name of the new database.
    This function ignores the original database name in the backup file and restores the name of the new database by using DRS.
    Constraints:
    - The backup file contains only one database.
    - The backup file is a full backup file and restored at a time. Select **Full** for **Backup File Format** and **Yes** for **Last Backup Migration**.
  --target_db_info.file_id
    optional    string    body    ID of the RDS for SQL Server backup file. This parameter is mandatory when full RDS backup is used for restoration. You can obtain the value from the RDS backup management page.
  --target_db_info.ms_file_stream_status
    optional    string    body    Whether FileStream is enabled for the destination instance. You can obtain the value from the API for querying RDS for SQL Server details.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS CreateReplicationJob/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CreateReplicationJob/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_info": {
      "bucket_name": "string",
      "file_source": "OBS",
      "files": [
        {
          "name": "string",
          "obs_path": "string",
          "rds_source_instance_id": "string",
          "rds_version": "string"
        }
      ]
    },
    "base_info": {
      "description": "string",
      "engine_type": "sqlserver",
      "enterprise_project_id": "string",
      "name": "DRS-0001",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    },
    "options": {
      "db_names": [
        {}
      ],
      "is_cover": true,
      "is_default_restore": true,
      "is_delete_backup_file": true,
      "is_last_backup": true,
      "is_precheck": true,
      "recovery_mode": "full",
      "reset_db_name_map": {
        "{*}": "value"
      }
    },
    "target_db_info": {
      "file_id": "string",
      "ms_file_stream_status": "string",
      "target_instance_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS CreateReplicationJob/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "0667845a-6291-4e2a-95b0-190c0abjb703"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
