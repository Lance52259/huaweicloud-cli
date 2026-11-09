# ListAuditBackupInfo

Obtaining All Backup Information

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/audit/{{instance_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --page
    required    integer    body    Current page
  --size
    required    integer    body    Pagination size.
  --end_time
    optional    string    body    End time
  --start_time
    optional    string    body    Start time, in yyyy-MM-dd HH:mm:ss format.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListAuditBackupInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListAuditBackupInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "2025-07-11 03:00:00",
    "page": 1,
    "size": 10,
    "start_time": "2025-07-10 03:00:00"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListAuditBackupInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].backup_task_fail_reason
    string    Backup Failure Cause
  data_list.[N].backup_time
    string    Backup time, in yyyy-MM-dd HH:mm:ss format.
  data_list.[N].deleted
    boolean    Marking deletion
  data_list.[N].end_time
    string    Backup end time, in yyyy-MM-dd HH:mm:ss format.
  data_list.[N].file_size
    integer    File size
  data_list.[N].file_size_unit
    string    Unit of the file size.
    - Byte
    - KB
    - MB
    - GB
  data_list.[N].id
    string    Backup ID.
  data_list.[N].mode
    string    Backup modes
    - AUTO: automatic backup
  data_list.[N].name
    string    backup_name
  data_list.[N].percentage
    integer    Backup progress
  data_list.[N].progress
    string    Progress. The value can be:
    - CLEAN_AFTER_FAILED: The cleanup fails.
    - DELETING
    - DELETED
    - DELETE_FAIL: deletion failed
    - RESTORING_WAITING: waiting for restoration
    - RESTORING
    - RESTORED
    - RESTORE_FAIL: restoration failed
    - BACKUP_WAITING: waiting for backup
    - FILE_UPLOAD_WAITING: The backup file is waiting to be uploaded.
    - FILE_UPLOADING: uploading
    - AUTO_BACKUPING: automatic backup in progress
    - AUTO_BACKUPED: automatic backup completed
    - AUTO_BACKUP_FAIL: automatic backup failed
    - MANUAL_BACKUPING: manual backup in progress
    - MANUAL_BACKUPED: manual backup completed
    - MANUAL_BACKUP_FAIL: manual backup failed
    - ISAP_WAITING: ISAP waiting for backup
    - ISAP_BACKUPING: ISAP backup in progress
    - ISAP_BACKUPED: ISAP backup completed
    - ISAP_BACKUP_FAIL: ISAP backup failed
    - ISAP_FILE_UPLOAD_WAITING: The backup file is waiting to be uploaded.
    - ISAP_FILE_UPLOADING: ISAP uploading
  data_list.[N].restore_task_fail_reason
    string    Restoration Failure Cause
  data_list.[N].sha256
    string    File SHA256
  data_list.[N].start_time
    string    Backup start time, in yyyy-MM-dd HH:mm:ss format.
  total_num
    integer    Specifies the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "backup_task_fail_reason": null,
      "backup_time": "2025-08-20 16:30:00",
      "deleted": false,
      "end_time": "2025-08-20 15:59:59",
      "file_size": 20,
      "file_size_unit": "Byte",
      "id": "XwRQyJgBhN3UjKKc3yhJ",
      "mode": "AUTO",
      "name": "auto_backup_20250820-00_00~23_59",
      "percentage": 0,
      "progress": "RESTORED",
      "restore_task_fail_reason": null,
      "sha256": "59869db34853933b239f1e2219cf7d431da006aa919635478511fabbfc8849d2",
      "start_time": "2025-08-19 16:00:00"
    }
  ],
  "total_num": 1
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
