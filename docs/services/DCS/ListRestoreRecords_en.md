# ListRestoreRecords

This API is used to query the restoration records of a specific DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/restores`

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
    optional    string    query    Start time of the period to be queried. Format: yyyyMMddHHmmss, for example, 20170718235959.
  --end_time
    optional    string    query    End time of the period to be queried. Format: yyyyMMddHHmmss, for example, 20170718235959.
  --limit
    optional    integer    query    Number of records displayed per page.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS ListRestoreRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListRestoreRecords --skeleton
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
hcloud DCS ListRestoreRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  restore_record_response.[N].backup_id
    string    Backup ID.
  restore_record_response.[N].restore_id
    string    ID of the restoration record.
  restore_record_response.[N].backup_name
    string    Name of the backup record.
  restore_record_response.[N].updated_at
    string    Time when the restoration completed.
  restore_record_response.[N].restore_remark
    string    Description of the restoration.
  restore_record_response.[N].created_at
    string    Time when the restoration task was created.
  restore_record_response.[N].progress
    string    Restoration progress.
  restore_record_response.[N].error_code
    string    Error code displayed for a restoration failure.
     * `dcs.08.0001` - Failed to start the backup and restoration tool.
     * `dcs.08.0002` - Execution timed out.
     * `dcs.08.0003` - Failed to delete the bucket.
     * `dcs.08.0004` - Failed to obtain the AK/SK.
     * `dcs.08.0005` - Failed to create the bucket.
     * `dcs.08.0006` - Failed to query the backup data size.
     * `dcs.08.0007` - Failed to synchronize data during restoration.
     * `dcs.08.0008` - The scheduled backup task is not running. The instance is running other tasks.
  restore_record_response.[N].restore_name
    string    Name of a restoration record.
  restore_record_response.[N].backup_remark
    string    Description of the backup.
  restore_record_response.[N].status
    string    Restoration status.
     - **waiting**: The task is waiting to begin.
     - **restoring**: The restoration is in progress.
     - **succeed**: The restoration is successful.
     - **failed**: The restoration fails.
  total_num
    integer    Number of returned records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restore_record_response": [
    {
      "backup_id": "f4823e9e-fe9b-4ffd-be79-4e5d6de272bb",
      "backup_name": "backup_20170718000002",
      "backup_remark": {},
      "created_at": "2017-07-18T21:41:20.721Z",
      "error_code": {},
      "progress": "100.00",
      "restore_id": "a6155972-800c-4170-a479-3231e907d2f6",
      "restore_name": "restore_20170718214120",
      "restore_remark": "doctest",
      "status": "succeed",
      "updated_at": "2017-07-18T21:41:35.182Z"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
