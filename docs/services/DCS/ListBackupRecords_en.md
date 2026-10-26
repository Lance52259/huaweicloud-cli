# ListBackupRecords

This API is used to query the backup records of a specific DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --begin_time
    optional    string    query    Query start time (UTC). Format: yyyyMMddHHmmss, for example, 20170718235959.
  --end_time
    optional    string    query    End time of the query (UTC). Format: yyyyMMddHHmmss, for example, 20170718235959.
  --limit
    optional    integer    query    Number of records displayed per page.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS ListBackupRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListBackupRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS ListBackupRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of obtained backup records.
  backup_record_response.[N].backup_id
    string    Backup ID.
  backup_record_response.[N].period
    string    Backup execution time.
  backup_record_response.[N].backup_name
    string    Backup record name.
  backup_record_response.[N].instance_id
    string    Instance ID.
  backup_record_response.[N].size
    integer    Size of the backup file (byte).
  backup_record_response.[N].backup_type
    string    Backup type.
     - **manual**: manual backup
     - **auto**: automatic backup
  backup_record_response.[N].created_at
    string    Time when the backup task is created.
  backup_record_response.[N].updated_at
    string    Time when DCS instance backup is completed.
  backup_record_response.[N].progress
    string    Backup progress.
  backup_record_response.[N].error_code
    string    Error code displayed for a backup failure.
     * `dcs.08.0001` - Failed to start the backup and restoration tool.
     * `dcs.08.0002` - Execution timed out.
     * `dcs.08.0003` - Failed to delete the bucket.
     * `dcs.08.0004` - Failed to obtain the AK/SK.
     * `dcs.08.0005` - Failed to create the bucket.
     * `dcs.08.0006` - Failed to query the backup data size.
     * `dcs.08.0007` - Failed to synchronize data during restoration.
     * `dcs.08.0008` - The scheduled backup task is not running. The instance is running other tasks.
  backup_record_response.[N].remark
    string    Description of DCS instance backup.
  backup_record_response.[N].status
    string    Backup status. The options are as follows:
     - **waiting**: The task is waiting to begin.
     - **backuping**: DCS instance backup is in progress.
     - **succeed**: DCS instance backup succeeded.
     - **failed**: DCS instance backup failed.
     - **expired**: The backup file has expired.
     - **deleted**: The backup file has been deleted manually.
  backup_record_response.[N].is_support_restore
    string    Whether restoration is supported. Options: **TRUE** and **FALSE**.
  backup_record_response.[N].backup_format
    string    backup file type
  backup_record_response.[N].execution_at
    string    executed time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_record_response": [
    {
      "backup_id": "4631832a-14c6-45b0-a0b3-3abd8f591ad1",
      "backup_name": "backup_20190510163116",
      "backup_type": "manual",
      "created_at": "2019-05-10T08:31:16.166Z",
      "error_code": {},
      "execution_at": "2019-05-10T08:31:21.461Z",
      "instance_id": "5560df16-cebf-4473-95c4-d1b573c16e79",
      "is_support_restore": "TRUE",
      "period": {},
      "progress": "100.00",
      "remark": "001",
      "size": 880232,
      "status": "succeed",
      "updated_at": "2019-05-10T08:32:30.546Z"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
